// @author Seok Kyun. Choi.
// @since 2026-12-10
package tokenstore

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// File은 OAuth 토큰(리프레시 토큰 포함)을 권한 0600 JSON 파일 하나에 둔다.
type File struct{ Path string }

// Load는 저장된 토큰을 돌려준다. 파일이 없거나 토큰이 비었으면 google.ErrNoToken이다.
func (f File) Load() (*google.Token, error) {
	data, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, google.ErrNoToken
	}
	if err != nil {
		return nil, fmt.Errorf("토큰 파일을 읽을 수 없습니다 (%s): %w", f.Path, err)
	}
	var tok google.Token
	if err := json.Unmarshal(data, &tok); err != nil {
		return nil, fmt.Errorf("토큰 파일 형식이 잘못됐습니다 (%s)", f.Path)
	}
	if tok.AccessToken == "" && tok.RefreshToken == "" {
		return nil, google.ErrNoToken
	}
	return &tok, nil
}

// Save는 토큰을 임시 파일에 쓴 뒤 바꿔치기해 저장한다(권한 0600).
func (f File) Save(tok *google.Token) error {
	data, err := json.MarshalIndent(tok, "", "  ")
	if err != nil {
		return fmt.Errorf("토큰을 직렬화할 수 없습니다: %w", err)
	}
	dir := filepath.Dir(f.Path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("토큰 디렉터리를 만들 수 없습니다: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".token-*")
	if err != nil {
		return fmt.Errorf("토큰 임시 파일을 만들 수 없습니다: %w", err)
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), f.Path)
}

// Remove는 토큰 파일을 지우고 있었는지 알려 준다.
func (f File) Remove() (bool, error) {
	err := os.Remove(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
