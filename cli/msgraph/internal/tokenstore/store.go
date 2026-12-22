// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package tokenstore keeps the OAuth token of one profile in a 0600 JSON file.
package tokenstore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

// Stored is the file's content: the token set plus the fingerprint of the
// config refresh_token it was started from ("" when it came from a login).
// The fingerprint lets a refresh token imported later (a newer login stored
// elsewhere) win over this file, while a rotated token here wins over the
// unchanged seed.
type Stored struct {
	msgraph.Token
	Seed string `json:"seed,omitempty"`
	// BuiltinClient is true when the built-in client issued the token.
	BuiltinClient bool `json:"builtin_client,omitempty"`
}

// File is the token file of a profile.
type File struct{ Path string }

// Fingerprint is a short, non-reversible tag of a secret, safe to show.
func Fingerprint(secret string) string {
	if secret == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])[:12]
}

// Load returns the stored token, or (nil, nil) when there is none.
func (f File) Load() (*Stored, error) {
	data, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("토큰 파일을 읽을 수 없습니다 (%s): %w", f.Path, err)
	}
	var s Stored
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("토큰 파일 형식이 잘못됐습니다 (%s)", f.Path)
	}
	if s.AccessToken == "" && s.RefreshToken == "" {
		return nil, nil
	}
	return &s, nil
}

// Save writes the token atomically with permission 0600.
func (f File) Save(s *Stored) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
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
