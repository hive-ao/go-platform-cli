// @author Seok Kyun. Choi.
// @since 2026-12-23

package oauthlogin

import (
	"context"
	"sync"
	"time"
)

// Source는 갱신 토큰 하나에서 접근 토큰을 내준다. 갱신은 Refresh 한 길로만 한다.
// Path가 있으면 그 파일의 잠금을 잡고 저장값을 다시 읽은 뒤 갱신하므로, 같은
// 프로필을 여러 프로세스가 동시에 불러도 갱신은 한 번이다.
type Source struct {
	// RefreshToken은 저장값이 없을 때 쓰는 갱신 토큰(설정에서 온 것)이다.
	RefreshToken string
	Refresh      func(ctx context.Context, refreshToken string) (CloudToken, error)
	// Path는 잠글 토큰 파일이다. 비면 파일을 쓰지 않는다(설정 내용 환경 변수).
	Path string
	// Load는 이 로그인의 저장값을 준다. 없으면 오류다. Path가 비면 부르지 않는다.
	Load func() (Token, error)
	// Save는 갱신 결과를 저장한다. Path가 비면 부르지 않는다.
	Save func(CloudToken) error
	// Force는 저장된 접근 토큰이 살아 있어도 갱신해 본다(로그인 확인).
	Force bool

	mu     sync.Mutex
	cached Token
}

// Token은 쓸 수 있는 접근 토큰을 준다. 실패해도 저장값은 지우지 않는다.
func (s *Source) Token(ctx context.Context) (Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if usable(s.cached) {
		return s.cached, nil
	}
	refresh := func() error {
		rt := s.RefreshToken
		if s.Path != "" && s.Load != nil {
			if stored, err := s.Load(); err == nil {
				if !s.Force && usable(stored) {
					s.cached = stored
					return nil
				}
				if stored.RefreshToken != "" {
					rt = stored.RefreshToken
				}
			}
		}
		t, err := s.Refresh(ctx, rt)
		if err != nil {
			return err
		}
		if s.Path != "" && s.Save != nil {
			if err := s.Save(t); err != nil {
				return err
			}
		}
		s.cached, s.RefreshToken = t.Token, t.RefreshToken
		return nil
	}
	var err error
	if s.Path == "" {
		err = refresh()
	} else {
		err = File{Path: s.Path}.Lock(ctx, refresh)
	}
	if err != nil {
		return Token{}, err
	}
	return s.cached, nil
}

func usable(t Token) bool {
	return t.AccessToken != "" && !t.Expired(time.Now(), refreshSkew)
}
