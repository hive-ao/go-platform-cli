// @author Seok Kyun. Choi.
// @since 2026-12-22

package config

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// Token sources reported by `auth status`.
const (
	SourceConfig = "config" // flag, environment variable or config value
	SourceFile   = "file"   // login token file
	SourceNone   = "none"
)

// ClientBuiltin is the client source of the built-in OAuth app.
const ClientBuiltin = "builtin"

// GitHubWebURL serves the OAuth endpoints of github.com. Tests replace it.
var GitHubWebURL = "https://github.com"

// AuthError is a missing or expired credential.
type AuthError struct{ Err error }

func (e *AuthError) Error() string { return e.Err.Error() }
func (e *AuthError) Unwrap() error { return e.Err }

// InputError is a setting or flag the user has to change.
type InputError struct{ Err error }

func (e *InputError) Error() string { return e.Err.Error() }
func (e *InputError) Unwrap() error { return e.Err }

// HostKey returns the lower-cased host[:port] of a profile host, or "" for
// github.com.
func HostKey(h string) string {
	h = strings.TrimSpace(h)
	if h == "" {
		return ""
	}
	if !strings.Contains(h, "://") {
		h = "https://" + h
	}
	u, err := url.Parse(h)
	if err != nil {
		return strings.ToLower(h)
	}
	switch host := strings.ToLower(u.Host); host {
	case "github.com", "api.github.com":
		return ""
	default:
		return host
	}
}

// Endpoint returns the OAuth endpoints of the server a profile host targets.
func Endpoint(host string) oauthlogin.Endpoint {
	base := GitHubWebURL
	if key := HostKey(host); key != "" {
		scheme := "https"
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(host)), "http://") {
			scheme = "http"
		}
		base = scheme + "://" + key
	}
	return oauthlogin.Endpoint{
		DeviceCodeURL: base + "/login/device/code",
		TokenURL:      base + "/login/oauth/access_token",
	}
}

// OAuthClient is the client used with the profile's server.
func (c *Config) OAuthClient(clientID string) oauthlogin.Client {
	return oauthlogin.Client{
		ClientID: clientID,
		Endpoint: Endpoint(c.Default.Host),
		Timeout:  time.Duration(c.Default.Timeout) * time.Second,
	}
}

// ClientChoice is the OAuth client picked for a new login or for refreshing
// the config's refresh token. Source is "config", "builtin" or "".
type ClientChoice struct {
	ID      string
	Builtin bool
	Source  string
}

// ChooseClient picks the OAuth client: --builtin-client, then the user's own
// (--client-id, GITHUB_CLI_CLIENT_ID, profile client_id unless the profile
// says builtin_client), then the built-in one.
func (c *Config) ChooseClient(flagID string, flagBuiltin bool) (ClientChoice, error) {
	if flagID != "" && flagBuiltin {
		return ClientChoice{}, &InputError{errors.New("--client-id와 --builtin-client는 함께 쓸 수 없습니다")}
	}
	wantBuiltin := flagBuiltin
	if !wantBuiltin {
		id := flagID
		if id == "" {
			id = os.Getenv("GITHUB_CLI_CLIENT_ID")
		}
		if id == "" && c.Default.BuiltinClient {
			wantBuiltin = true
		} else if id == "" {
			id = c.Default.ClientID
		}
		if id != "" {
			return ClientChoice{ID: id, Source: SourceConfig}, nil
		}
	}

	enterprise := HostKey(c.Default.Host) != ""
	switch {
	case enterprise:
		return ClientChoice{}, &InputError{errors.New("GitHub Enterprise 프로필은 그 서버에 등록한 client_id가 있어야 합니다 (profiles.<이름>.client_id 또는 --client-id)")}
	case BuiltinClientID != "":
		return ClientChoice{ID: BuiltinClientID, Builtin: true, Source: ClientBuiltin}, nil
	case wantBuiltin:
		return ClientChoice{}, &InputError{errors.New("내장 OAuth 클라이언트가 없는 빌드입니다. client_id를 설정하세요")}
	}
	return ClientChoice{}, &InputError{errors.New("OAuth client_id가 없습니다 (profiles.<이름>.client_id, GITHUB_CLI_CLIENT_ID 또는 --client-id)")}
}

// FromConfigData reports whether the config came from the environment. Login
// token files are then neither read nor written.
func FromConfigData() bool { return configsrc.Active(ConfigDataEnv) }

// tokenDir is ~/.github-cli/tokens.
func tokenDir() (string, error) {
	path, err := DefaultPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), "tokens"), nil
}

// TokenFile returns the login token file of a profile.
func TokenFile(profile string) (oauthlogin.File, error) {
	dir, err := tokenDir()
	if err != nil {
		return oauthlogin.File{}, err
	}
	return oauthlogin.File{Path: filepath.Join(dir, url.PathEscape(profile)+".json")}, nil
}

// loginToken returns the profile's stored login when it was issued by the
// server the profile host targets, else oauthlogin.ErrNoToken.
func loginToken(profile, host string) (oauthlogin.File, *oauthlogin.Stored, error) {
	f, err := TokenFile(profile)
	if err != nil {
		return f, nil, err
	}
	if FromConfigData() {
		return f, nil, oauthlogin.ErrNoToken
	}
	s, err := f.Load()
	if err == nil && s.Host != HostKey(host) {
		return f, nil, oauthlogin.ErrNoToken // 다른 서버의 토큰은 보내지 않는다.
	}
	return f, s, err
}

// loginProfiles lists the profile names that have a github.com login file.
func loginProfiles() []string {
	dir, err := tokenDir()
	if err != nil || FromConfigData() {
		return nil
	}
	paths, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	var names []string
	for _, p := range paths {
		name, err := url.PathUnescape(strings.TrimSuffix(filepath.Base(p), ".json"))
		if err != nil {
			continue
		}
		if _, _, err := loginToken(name, ""); err == nil {
			names = append(names, name)
		}
	}
	return names
}

// Login returns the profile's usable stored login.
func (c *Config) Login() (oauthlogin.File, *oauthlogin.Stored, error) {
	return loginToken(c.Active, c.Default.Host)
}

// StoredClient builds the client that issued a stored token.
func (c *Config) StoredClient(s oauthlogin.Stored) (oauthlogin.Client, error) {
	return c.OAuthClient(s.ClientID), nil
}

// ExpiresAt parses oauth_expires_at. A blank value is the zero time.
func (c *Config) ExpiresAt() (time.Time, error) {
	v := strings.TrimSpace(c.Default.OAuthExpiresAt)
	if v == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, &InputError{errors.New("oauth_expires_at은 RFC 3339 형식이어야 합니다 (예: 2026-01-02T15:04:05Z)")}
	}
	return t, nil
}

// AccessToken returns the token API calls use: the flag, environment or config
// token, else the login token file (refreshed when it is about to expire). A
// config oauth_token is never refreshed. With no token at all it returns "".
func (c *Config) AccessToken(ctx context.Context) (string, error) {
	switch c.TokenSource {
	case SourceConfig:
		if c.FromOAuthToken {
			exp, err := c.ExpiresAt()
			if err != nil {
				return "", err
			}
			if !exp.IsZero() && !time.Now().Before(exp) {
				return "", &AuthError{fmt.Errorf("설정의 oauth_token이 만료됐습니다(%s). auth refresh 또는 auth login으로 새 토큰을 받으세요", exp.Format(time.RFC3339))}
			}
		}
		return c.Default.Token, nil
	case SourceFile:
		f, _, err := c.Login()
		if err != nil {
			return "", &AuthError{err}
		}
		s, err := f.Fresh(ctx, c.StoredClient)
		if err != nil {
			return "", err
		}
		if s.Token().Expired(time.Now(), 0) {
			return "", &AuthError{errors.New("로그인 토큰이 만료됐습니다. auth login으로 다시 로그인하세요")}
		}
		return s.AccessToken, nil
	}
	return "", nil
}
