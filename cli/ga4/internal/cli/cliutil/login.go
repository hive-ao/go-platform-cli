// @author Seok Kyun. Choi.
// @since 2026-12-23

package cliutil

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/oauth2"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// Where the login token of a profile comes from.
const (
	TokenConfig = "config"
	TokenFile   = "file"
	TokenNone   = "none"
)

// LoginSource is the hive cloud login of the selected profile: the config's
// refresh_token, else the token file. It returns nil and TokenNone when there
// is none. A token file is locked and its access token shared between
// processes; a config token is refreshed in memory, and with config data from
// the environment nothing is written.
func LoginSource(cfg *config.Config) (*oauthlogin.Source, string, error) {
	src := &oauthlogin.Source{Refresh: oauthlogin.Cloud{}.Refresh}
	if rt := cfg.Default.RefreshToken; rt != "" {
		// A token the cloud did not issue is never sent to the cloud.
		if !cfg.Default.BuiltinClient {
			return nil, TokenConfig, &AuthError{Err: errors.New("설정의 refresh_token은 하이브 로그인(auth export)으로 받은 것만 쓸 수 있습니다 — builtin_client: true를 함께 넣으세요")}
		}
		src.RefreshToken = rt
		return src, TokenConfig, nil
	}
	path, err := config.TokenPath(cfg.Active)
	if err != nil {
		return nil, TokenNone, err
	}
	file := oauthlogin.File{Path: path}
	stored, err := file.Load()
	if errors.Is(err, oauthlogin.ErrNoToken) {
		return nil, TokenNone, nil
	}
	if err != nil {
		return nil, TokenNone, &AuthError{Err: err}
	}
	src.RefreshToken = stored.RefreshToken
	if configsrc.Active(config.ConfigDataEnv) {
		return src, TokenFile, nil
	}
	src.Path = path
	src.Load = func() (oauthlogin.Token, error) {
		s, err := file.Load()
		if err != nil {
			return oauthlogin.Token{}, err
		}
		return s.Token(), nil
	}
	src.Save = func(t oauthlogin.CloudToken) error {
		if err := file.Save(oauthlogin.Stored{BuiltinClient: true}.With(t.Token)); err != nil {
			return fmt.Errorf("갱신한 토큰을 저장할 수 없습니다: %w", err)
		}
		return nil
	}
	return src, TokenFile, nil
}

// oauthTokens adapts a Source to oauth2.
type oauthTokens struct {
	ctx context.Context
	src *oauthlogin.Source
}

// Token implements oauth2.TokenSource.
func (o oauthTokens) Token() (*oauth2.Token, error) {
	t, err := o.src.Token(o.ctx)
	if err != nil {
		return nil, err
	}
	return &oauth2.Token{AccessToken: t.AccessToken, TokenType: "Bearer", Expiry: t.ExpiresAt}, nil
}
