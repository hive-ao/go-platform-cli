// @author Seok Kyun. Choi.
// @since 2026-12-22
package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
)

// Profile is the client and token of one entry of the profiles section.
type Profile struct {
	ClientSecretFile string `mapstructure:"client_secret_file"`
	ClientID         string `mapstructure:"client_id"`
	ClientSecret     string `mapstructure:"client_secret"`
	RefreshToken     string `mapstructure:"refresh_token"`
	BuiltinClient    bool   `mapstructure:"builtin_client"`
}

// Values of Client.Source besides "file:<path>".
const (
	SourceConfig  = "config"
	SourceBuiltin = "builtin"
)

// Client is the OAuth client chosen for a command.
type Client struct {
	// OAuth is ready to use apart from the redirect URL.
	OAuth  *oauth2.Config
	Source string
}

// Builtin reports whether the client is the one the CLI ships with.
func (c Client) Builtin() bool { return c.Source == SourceBuiltin }

var (
	// ErrNoClient means there is neither a user client nor a built-in one.
	ErrNoClient = errors.New("OAuth 클라이언트가 없습니다")
	// ErrNoBuiltinClient means the built-in client was asked for but not registered.
	ErrNoBuiltinClient = errors.New("이 빌드에는 내장 OAuth 클라이언트가 없습니다 — 내 OAuth 클라이언트를 설정하세요 (README 'OAuth 클라이언트 준비')")
)

// OAuthClient chooses the client: the built-in one when builtin is set,
// otherwise client_id, then the client_secret_file JSON, then the built-in
// one. An explicitly configured file that is missing is an error rather than a
// reason to fall back. The returned error wraps os.ErrNotExist or ErrNoClient
// when no client exists.
func (c *Config) OAuthClient(builtin bool) (Client, error) {
	if builtin {
		return builtinClient()
	}
	if c.Default.ClientID != "" {
		return Client{Source: SourceConfig, OAuth: &oauth2.Config{
			ClientID:     c.Default.ClientID,
			ClientSecret: c.Default.ClientSecret,
			Endpoint:     google.Endpoint,
			Scopes:       youtube.Scopes,
		}}, nil
	}
	path, err := c.ClientSecretPath()
	if err != nil {
		return Client{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if strings.TrimSpace(c.Default.ClientSecretFile) == "" && BuiltinClientID != "" {
			return builtinClient()
		}
		return Client{}, fmt.Errorf("%w: %w", ErrNoClient, err)
	}
	if err != nil {
		return Client{}, fmt.Errorf("OAuth 클라이언트 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}
	oauthCfg, err := youtube.OAuthConfig(data, "")
	if err != nil {
		return Client{}, &ClientFileError{Path: path, Err: err}
	}
	return Client{Source: "file:" + path, OAuth: oauthCfg}, nil
}

// ClientFileError is a client secret JSON that cannot be parsed.
type ClientFileError struct {
	Path string
	Err  error
}

// Error implements the error interface.
func (e *ClientFileError) Error() string {
	return fmt.Sprintf("OAuth 클라이언트 파일 형식이 잘못됐습니다 (%s): %v", e.Path, e.Err)
}

// Unwrap returns the wrapped error.
func (e *ClientFileError) Unwrap() error { return e.Err }

func builtinClient() (Client, error) {
	if BuiltinClientID == "" {
		return Client{}, ErrNoBuiltinClient
	}
	return Client{Source: SourceBuiltin, OAuth: &oauth2.Config{
		ClientID: BuiltinClientID,
		Endpoint: google.Endpoint,
		Scopes:   youtube.Scopes,
	}}, nil
}

// applyProfile copies the selected profiles entry into Default. An entry that
// names a client replaces the whole default client; one that does not shares
// it. A token is never shared: default.refresh_token belongs to the profile
// "default" — and, when it has no entry, to the one default.profile names.
func applyProfile(cfg *Config, fileProfile string, entries []string) {
	// viper lower-cases map keys.
	name := strings.ToLower(strings.TrimSpace(cfg.Default.Profile))
	if name == "" {
		name = DefaultProfile
	}
	p := cfg.Profiles[name]
	if p == nil && slices.Contains(entries, name) {
		p = &Profile{}
	}
	if p == nil {
		if name != DefaultProfile && name != fileProfile {
			cfg.Default.RefreshToken = ""
			cfg.undeclared = len(entries) > 0 && os.Getenv("YOUTUBE_CLI_REFRESH_TOKEN") == ""
			cfg.declared = declaredProfiles(fileProfile, entries)
		}
		return
	}
	d := &cfg.Default
	if p.ClientID != "" || p.ClientSecretFile != "" || p.BuiltinClient {
		d.ClientID, d.ClientSecret = p.ClientID, p.ClientSecret
		d.ClientSecretFile, d.BuiltinClient = p.ClientSecretFile, p.BuiltinClient
	}
	d.RefreshToken = p.RefreshToken
}

// CheckProfile fails when the config has a profiles section and the selected
// profile is declared nowhere: no entry, not default or default.profile, no
// token in the environment and no token file. Commands that need a token call
// it before any request.
func (c *Config) CheckProfile() error {
	if !c.undeclared {
		return nil
	}
	path, err := c.TokenPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return nil
	}
	name, err := c.ResolveProfile()
	if err != nil {
		return err
	}
	return fmt.Errorf("프로필 %q이(가) 없습니다 — 설정에 있는 프로필: %s (새로 만들려면 auth login --profile %s)", name, strings.Join(c.declared, ", "), name)
}

// declaredProfiles lists the names the config knows, sorted.
func declaredProfiles(fileProfile string, entries []string) []string {
	names := append([]string{DefaultProfile}, entries...)
	if fileProfile != "" {
		names = append(names, fileProfile)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// applyClientOverrides puts environment variables and flags back on top of
// the profile entry.
func applyClientOverrides(cfg *Config, flags *pflag.FlagSet) {
	set := func(dst *string, env string) {
		if v := os.Getenv(env); v != "" {
			*dst = v
		}
	}
	d := &cfg.Default
	set(&d.ClientSecretFile, "YOUTUBE_CLI_CLIENT_SECRET_FILE")
	set(&d.ClientID, "YOUTUBE_CLI_CLIENT_ID")
	set(&d.ClientSecret, "YOUTUBE_CLI_CLIENT_SECRET")
	set(&d.RefreshToken, "YOUTUBE_CLI_REFRESH_TOKEN")
	if b, err := strconv.ParseBool(os.Getenv("YOUTUBE_CLI_BUILTIN_CLIENT")); err == nil {
		d.BuiltinClient = b
	}
	if flags != nil {
		if f := flags.Lookup("client-secret-file"); f != nil && f.Changed {
			d.ClientSecretFile = f.Value.String()
		}
	}
}
