// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/oauth2"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/login"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/tokenstore"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// Credential is the refresh token a command uses now.
type Credential struct {
	RefreshToken string
	// Source is config, file or none.
	Source string
	// Builtin reports that the hive cloud issued the token.
	Builtin bool
	// Rotated reports that a newer login in the token file replaces the
	// config's refresh_token.
	Rotated bool
	// Expiry is the access token expiry written in the token file.
	Expiry time.Time
	// File is the profile's token file, set up to be saved again as it is.
	File tokenstore.File
	// Err is why an existing token file could not be read.
	Err error
}

// Resolve picks the config's refresh_token — or the token file when it was
// logged in over that very value — and otherwise the token file.
func Resolve(ctx context.Context, cfg *config.Config) (Credential, error) {
	path, err := cfg.TokenPath()
	if err != nil {
		return Credential{}, err
	}
	file := tokenstore.File{Path: path}
	cred := Credential{Source: "none", Builtin: cfg.Default.BuiltinClient, File: file}
	tok, err := file.Load(ctx)
	if seed := cfg.Default.RefreshToken; seed != "" {
		cred.Source, cred.RefreshToken = "config", seed
		if err != nil || tok.RefreshToken == "" || file.ConfigSeed() != tokenstore.Fingerprint(seed) {
			return cred, nil
		}
		cred.Rotated = tok.RefreshToken != seed
	} else if err != nil {
		if !errors.Is(err, youtube.ErrNoToken) {
			cred.Err = err
		}
		cred.File.Builtin = cred.Builtin
		return cred, nil
	}
	cred.Source, cred.RefreshToken, cred.Expiry = "file", tok.RefreshToken, tok.Expiry
	cred.Builtin = file.BuiltinClient()
	cred.File.Builtin, cred.File.Granted, cred.File.Seed = cred.Builtin, file.Scopes(), file.ConfigSeed()
	return cred, nil
}

// NewClient builds the SDK client for cfg. Tests replace it to point the
// commands at a fake server; it is not otherwise a configuration point.
var NewClient = func(ctx context.Context, cfg *config.Config) (*youtube.Client, error) {
	if err := cfg.CheckProfile(); err != nil {
		return nil, &ArgError{Err: err}
	}
	cred, err := Resolve(ctx, cfg)
	if err != nil {
		return nil, err
	}
	file := cred.File

	var store youtube.TokenStore
	if cred.Source == "config" {
		store = tokenstore.Memory{RefreshToken: cred.RefreshToken}
	} else {
		// A token file is bound to the client that issued it, and a refresh
		// must keep its seed.
		store = file
		if configsrc.Active(config.ConfigDataEnv) {
			store = tokenstore.ReadOnly{Store: file}
		}
	}

	if cred.Builtin {
		return newCloudClient(ctx, cfg, cred)
	}
	// A token from the config or a file belongs to a user client; only a
	// login that has not happened yet may fall back to the cloud.
	var client config.Client
	if cred.Source != "none" {
		client, err = cfg.TokenClient(false)
	} else {
		client, err = cfg.OAuthClient(false)
	}
	if err != nil {
		return nil, ClientError(cfg, err)
	}
	if client.Builtin() {
		profile, _ := cfg.ResolveProfile()
		return nil, &AuthError{Err: fmt.Errorf("로그인되어 있지 않습니다 (프로필 %s)", profile)}
	}
	c, err := youtube.NewClient(ctx, youtube.Options{OAuth: client.OAuth, Store: store})
	if errors.Is(err, youtube.ErrNoToken) {
		profile, _ := cfg.ResolveProfile()
		return nil, &AuthError{Err: fmt.Errorf("로그인되어 있지 않습니다 (프로필 %s)", profile)}
	}
	return c, err
}

// newCloudClient is a client whose token is refreshed only through the hive
// cloud. A token file is locked and its access token shared between
// processes; a config token is refreshed in memory, and with config data from
// the environment nothing is written.
func newCloudClient(ctx context.Context, cfg *config.Config, cred Credential) (*youtube.Client, error) {
	if cred.Source == "none" {
		if cred.Err != nil {
			return nil, cred.Err
		}
		profile, _ := cfg.ResolveProfile()
		return nil, &AuthError{Err: fmt.Errorf("로그인되어 있지 않습니다 (프로필 %s)", profile)}
	}
	src := &oauthlogin.Source{RefreshToken: cred.RefreshToken, Refresh: oauthlogin.Cloud{}.Refresh}
	if cred.Source == "file" && !configsrc.Active(config.ConfigDataEnv) {
		file := cred.File
		seed := tokenstore.Fingerprint(cfg.Default.RefreshToken)
		src.Path = file.Path
		src.Load = func() (oauthlogin.Token, error) {
			t, err := file.Load(ctx)
			if err != nil {
				return oauthlogin.Token{}, err
			}
			if !file.BuiltinClient() || (seed != "" && file.ConfigSeed() != seed) {
				return oauthlogin.Token{}, youtube.ErrNoToken
			}
			return oauthlogin.Token{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, ExpiresAt: t.Expiry}, nil
		}
		src.Save = func(t oauthlogin.CloudToken) error {
			out := tokenstore.File{Path: file.Path, Builtin: true, Granted: t.Scopes, Seed: file.ConfigSeed()}
			if len(out.Granted) == 0 {
				out.Granted = file.Scopes()
			}
			if err := out.Save(ctx, &oauth2.Token{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, TokenType: "Bearer", Expiry: t.ExpiresAt}); err != nil {
				return fmt.Errorf("갱신한 토큰을 저장할 수 없습니다: %w", err)
			}
			return nil
		}
	}
	return youtube.NewClient(ctx, youtube.Options{HTTPClient: oauth2.NewClient(ctx, cloudTokens{ctx, src})})
}

// cloudTokens adapts a Source to oauth2.
type cloudTokens struct {
	ctx context.Context
	src *oauthlogin.Source
}

// Token implements oauth2.TokenSource.
func (c cloudTokens) Token() (*oauth2.Token, error) {
	t, err := c.src.Token(c.ctx)
	if err != nil {
		return nil, err
	}
	return &oauth2.Token{AccessToken: t.AccessToken, TokenType: "Bearer", Expiry: t.ExpiresAt}, nil
}

// ClientError turns a Config.OAuthClient error into the command's error.
func ClientError(cfg *config.Config, err error) error {
	var fileErr *config.ClientFileError
	switch {
	case errors.As(err, &fileErr):
		return &AuthError{Err: fileErr}
	case errors.Is(err, config.ErrNoClient):
		path, perr := cfg.ClientSecretPath()
		if perr != nil {
			return perr
		}
		return &AuthError{Err: fmt.Errorf("OAuth 클라이언트 파일이 없습니다 (%s) — Google Cloud에서 데스크톱 앱 OAuth 클라이언트를 만들어 이 경로에 두거나 `youtube-cli config init --client-secret-file <경로>`로 지정하세요", path), NoHint: true}
	}
	return err
}

// Run is the shared body of every API command: load config, build the client,
// run fn under the configured timeout and print its result. fn returns the
// data and optional meta for WriteResult.
func Run(cmd *cobra.Command, fn func(ctx context.Context, c *youtube.Client) (any, *Meta, error)) error {
	return run(cmd, true, fn)
}

// RunLong is Run without the request timeout, for uploads that may take
// minutes; the user ends it with Ctrl-C.
func RunLong(cmd *cobra.Command, fn func(ctx context.Context, c *youtube.Client) (any, *Meta, error)) error {
	return run(cmd, false, fn)
}

func run(cmd *cobra.Command, bounded bool, fn func(ctx context.Context, c *youtube.Client) (any, *Meta, error)) error {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	if bounded {
		d := time.Duration(cfg.Default.Timeout) * time.Second
		if d <= 0 {
			d = 30 * time.Second
		}
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d)
		defer cancel()
	}
	client, err := NewClient(ctx, cfg)
	if err != nil {
		return err
	}
	data, meta, err := fn(ctx, client)
	if err != nil {
		return login.SanitizeError(err)
	}
	return WriteResult(cmd.OutOrStdout(), cfg, data, meta)
}

// Split splits a comma-separated flag value, trimming blanks.
func Split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Args builds an ArgError from a format.
func Args(format string, a ...any) error { return &ArgError{Err: fmt.Errorf(format, a...)} }

// ParseTime parses an RFC 3339 flag value (e.g. 2026-10-20T09:00:00+09:00).
func ParseTime(flag, v string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, Args("--%s는 RFC 3339 형식이어야 합니다 (예: 2026-10-20T09:00:00+09:00): %q", flag, v)
	}
	return t, nil
}

// CheckPrivacy validates a --privacy value.
func CheckPrivacy(v string) error {
	switch v {
	case youtube.PrivacyPrivate, youtube.PrivacyUnlisted, youtube.PrivacyPublic:
		return nil
	}
	return Args("--privacy는 private, unlisted, public 중 하나여야 합니다: %q", v)
}
