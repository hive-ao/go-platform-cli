// @author Seok Kyun. Choi.
// @since 2026-10-09
package tokenstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
)

// File is a youtube.TokenStore that keeps the OAuth token (with its refresh
// token) in one JSON file with permission 0600.
type File struct{ Path string }

// Load returns the stored token, or youtube.ErrNoToken when the file is
// missing or holds no token.
func (f File) Load(context.Context) (*oauth2.Token, error) {
	data, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, youtube.ErrNoToken
	}
	if err != nil {
		return nil, fmt.Errorf("토큰 파일을 읽을 수 없습니다 (%s): %w", f.Path, err)
	}
	var tok oauth2.Token
	if err := json.Unmarshal(data, &tok); err != nil {
		return nil, fmt.Errorf("토큰 파일 형식이 잘못됐습니다 (%s): %w", f.Path, err)
	}
	if tok.AccessToken == "" && tok.RefreshToken == "" {
		return nil, youtube.ErrNoToken
	}
	return &tok, nil
}

// Save writes the token atomically (temp file + rename) with permission 0600.
func (f File) Save(_ context.Context, tok *oauth2.Token) error {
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

// Remove deletes the token file and reports whether one existed.
func (f File) Remove() (bool, error) {
	err := os.Remove(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
