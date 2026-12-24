// @author Seok Kyun. Choi.
// @since 2026-10-09
package tokenstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
type File struct {
	Path string
	// Builtin is written with the token: a refresh token only works with the
	// client that issued it.
	Builtin bool
	// Granted is written with a cloud login's token.
	Granted []string
	// Seed is written with the token: the fingerprint of the refresh_token the
	// config held at login. While the config keeps that value this file's
	// newer token is used instead; a changed value wins again.
	Seed string
}

// stored is the file's content.
type stored struct {
	oauth2.Token
	BuiltinClient bool     `json:"builtin_client,omitempty"`
	Scopes        []string `json:"scopes,omitempty"`
	Seed          string   `json:"seed,omitempty"`
}

// BuiltinClient reports whether the stored token was issued to the built-in
// client; false when there is no readable token.
func (f File) BuiltinClient() bool {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return false
	}
	var s stored
	return json.Unmarshal(data, &s) == nil && s.BuiltinClient
}

// Scopes are the granted scopes written by a cloud login.
func (f File) Scopes() []string {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return nil
	}
	var s stored
	_ = json.Unmarshal(data, &s)
	return s.Scopes
}

// ConfigSeed is the Seed written in the file; empty when there is none.
func (f File) ConfigSeed() string {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return ""
	}
	var s stored
	_ = json.Unmarshal(data, &s)
	return s.Seed
}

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
	data, err := json.MarshalIndent(stored{Token: *tok, BuiltinClient: f.Builtin, Scopes: f.Granted, Seed: f.Seed}, "", "  ")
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

// Fingerprint is a short, non-reversible tag of a secret, safe to show.
func Fingerprint(secret string) string {
	if secret == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])[:12]
}

// Memory holds a refresh token that came from the configuration; nothing is
// ever written.
type Memory struct{ RefreshToken string }

// Load implements youtube.TokenStore.
func (m Memory) Load(context.Context) (*oauth2.Token, error) {
	return &oauth2.Token{RefreshToken: m.RefreshToken}, nil
}

// Save implements youtube.TokenStore and keeps nothing.
func (Memory) Save(context.Context, *oauth2.Token) error { return nil }

// ReadOnly loads from Store and discards saves.
type ReadOnly struct{ Store youtube.TokenStore }

// Load implements youtube.TokenStore.
func (r ReadOnly) Load(ctx context.Context) (*oauth2.Token, error) { return r.Store.Load(ctx) }

// Save implements youtube.TokenStore and keeps nothing.
func (ReadOnly) Save(context.Context, *oauth2.Token) error { return nil }
