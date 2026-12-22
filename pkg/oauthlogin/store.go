// @author Seok Kyun. Choi.
// @since 2026-12-22

package oauthlogin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Stored는 로그인 토큰 파일의 내용이다. 토큰은 발급한 클라이언트·서버에 묶이므로
// 함께 적는다.
type Stored struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiresAt    time.Time `json:"expires_at,omitzero"`
	ClientID     string    `json:"client_id"`
	// BuiltinClient는 CLI에 내장된 클라이언트로 받았는지다.
	BuiltinClient bool `json:"builtin_client,omitempty"`
	// Host는 토큰을 발급한 서버다(빈 값은 공용 서비스).
	Host string `json:"host,omitempty"`
}

// Token은 파일에 적힌 토큰 쌍이다.
func (s Stored) Token() Token {
	return Token{AccessToken: s.AccessToken, RefreshToken: s.RefreshToken, ExpiresAt: s.ExpiresAt}
}

// With는 토큰 쌍만 t로 바꾼 사본이다.
func (s Stored) With(t Token) Stored {
	s.AccessToken, s.RefreshToken, s.ExpiresAt = t.AccessToken, t.RefreshToken, t.ExpiresAt
	return s
}

// ErrNoToken은 로그인 토큰 파일이 없을 때의 오류다.
var ErrNoToken = errors.New("로그인 토큰이 없습니다. auth login으로 로그인하세요")

// File은 0600 로그인 토큰 파일이다.
type File struct{ Path string }

// Load는 저장된 토큰을 읽는다. 파일이 없으면 ErrNoToken이다.
func (f File) Load() (*Stored, error) {
	data, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoToken
	}
	if err != nil {
		return nil, fmt.Errorf("토큰 파일을 읽을 수 없습니다: %w", err)
	}
	var s Stored
	if err := json.Unmarshal(data, &s); err != nil || s.AccessToken == "" {
		return nil, fmt.Errorf("토큰 파일이 깨졌습니다(%s). auth login으로 다시 로그인하세요", f.Path)
	}
	return &s, nil
}

// Save는 임시 파일에 쓰고 바꿔치기한다(읽는 쪽이 반쪽 파일을 보지 않는다).
func (f File) Save(s Stored) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("토큰을 직렬화할 수 없습니다: %w", err)
	}
	dir := filepath.Dir(f.Path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("토큰 디렉터리를 만들 수 없습니다: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".token-*") // 0600으로 만들어진다.
	if err != nil {
		return fmt.Errorf("토큰 파일을 만들 수 없습니다: %w", err)
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), f.Path)
	}
	if err != nil {
		return fmt.Errorf("토큰 파일을 쓸 수 없습니다: %w", err)
	}
	return nil
}

// Remove는 토큰 파일을 지우고, 있었는지를 돌려준다.
func (f File) Remove() (bool, error) {
	err := os.Remove(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("토큰 파일을 지울 수 없습니다: %w", err)
	}
	return true, nil
}

// Lock은 토큰 파일의 배타 잠금(<Path>.lock)을 잡고 fn을 부른다. 다른 프로세스가
// 쥐고 있으면 풀릴 때까지(또는 ctx가 끝날 때까지) 기다린다.
func (f File) Lock(ctx context.Context, fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(f.Path), 0o700); err != nil {
		return fmt.Errorf("토큰 디렉터리를 만들 수 없습니다: %w", err)
	}
	lock, err := os.OpenFile(f.Path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("잠금 파일을 열 수 없습니다: %w", err)
	}
	defer lock.Close() // 닫으면 잠금도 풀린다.
	for {
		err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return fn()
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			return fmt.Errorf("토큰 파일을 잠글 수 없습니다: %w", err)
		}
		if err := sleepContext(ctx, 50*time.Millisecond); err != nil {
			return fmt.Errorf("토큰 파일 잠금을 기다리다 그만뒀습니다: %w", err)
		}
	}
}

// refreshSkew 안에 만료하는 접근 토큰은 미리 갱신한다.
const refreshSkew = time.Minute

// Fresh는 쓸 수 있는 접근 토큰이 든 저장값을 돌려준다. 만료가 가까우면 잠금을
// 잡고 파일을 다시 읽은 뒤 갱신하고, 새 쌍을 저장한 다음에 돌려준다(갱신하면 옛
// 쌍이 죽는 서버에서도 동시에 부른 쪽이 한 번만 갱신한다). client는 저장값에
// 맞는 OAuth 클라이언트를 만든다. 갱신 토큰이 없으면 그대로 돌려준다.
func (f File) Fresh(ctx context.Context, client func(Stored) (Client, error)) (*Stored, error) {
	s, err := f.Load()
	if err != nil || s.RefreshToken == "" || !s.Token().Expired(time.Now(), refreshSkew) {
		return s, err
	}
	err = f.Lock(ctx, func() error {
		if s, err = f.Load(); err != nil {
			return err
		}
		if s.RefreshToken == "" || !s.Token().Expired(time.Now(), refreshSkew) {
			return nil
		}
		return f.refresh(ctx, s, client)
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

// Rotate는 만료와 무관하게 한 번 갱신해 저장하고 새 저장값을 돌려준다.
func (f File) Rotate(ctx context.Context, client func(Stored) (Client, error)) (*Stored, error) {
	if _, err := f.Load(); err != nil {
		return nil, err // 로그인한 적이 없으면 잠금 파일도 만들지 않는다.
	}
	var s *Stored
	err := f.Lock(ctx, func() (err error) {
		if s, err = f.Load(); err != nil {
			return err
		}
		return f.refresh(ctx, s, client)
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

// refresh는 잠금을 쥔 채 s를 갱신하고 저장한다.
func (f File) refresh(ctx context.Context, s *Stored, client func(Stored) (Client, error)) error {
	c, err := client(*s)
	if err != nil {
		return err
	}
	t, err := c.Refresh(ctx, s.RefreshToken)
	if err != nil {
		return fmt.Errorf("토큰을 갱신할 수 없습니다(계속되면 auth login으로 다시 로그인하세요): %w", err)
	}
	*s = s.With(t)
	return f.Save(*s)
}
