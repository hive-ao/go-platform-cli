// @author Seok Kyun. Choi.
// @since 2026-12-10
package msgraph

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DefaultScopes is what login asks for: every resource the CLI covers.
// offline_access is what makes Azure AD return a refresh token.
var DefaultScopes = []string{
	"offline_access", "User.Read",
	"Mail.ReadWrite", "Mail.Send",
	"Calendars.ReadWrite",
	"Tasks.ReadWrite",
	"Files.ReadWrite.All",
	"Notes.ReadWrite.All",
}

// DefaultAuthority is the Azure AD login host.
const DefaultAuthority = "https://login.microsoftonline.com"

// ErrNoToken means there is no token to start from: log in first.
var ErrNoToken = errors.New("저장된 토큰이 없습니다")

// OAuthConfig describes the registered Azure app (a public client).
type OAuthConfig struct {
	ClientID string
	// ClientSecret is empty for a public client. Set it only when the app is
	// registered as confidential.
	ClientSecret string
	// Tenant is "common" (default), "organizations", "consumers", a tenant id
	// or a verified domain.
	Tenant string
	Scopes []string
	// Authority overrides DefaultAuthority (tests).
	Authority  string
	HTTPClient *http.Client
}

// Token is an OAuth token set.
type Token struct {
	AccessToken  string    `json:"access_token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Expiry       time.Time `json:"expiry,omitempty"`
	Scope        string    `json:"scope,omitempty"`
}

// Valid reports whether the access token is usable for at least a minute.
func (t *Token) Valid() bool {
	return t != nil && t.AccessToken != "" && (t.Expiry.IsZero() || time.Until(t.Expiry) > time.Minute)
}

func (c OAuthConfig) tenant() string {
	if c.Tenant == "" {
		return "common"
	}
	return c.Tenant
}

func (c OAuthConfig) authority() string {
	a := c.Authority
	if a == "" {
		a = DefaultAuthority
	}
	return strings.TrimRight(a, "/")
}

func (c OAuthConfig) scopes() []string {
	if len(c.Scopes) > 0 {
		return c.Scopes
	}
	return DefaultScopes
}

func (c OAuthConfig) httpc() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// NewPKCE returns a code verifier and its S256 challenge.
func NewPKCE() (verifier, challenge string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", fmt.Errorf("PKCE 값을 만들 수 없습니다: %w", err)
	}
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

// AuthURL is the consent page for the authorization-code flow with PKCE.
func (c OAuthConfig) AuthURL(redirect, state, challenge string) string {
	q := url.Values{
		"client_id":             {c.ClientID},
		"response_type":         {"code"},
		"redirect_uri":          {redirect},
		"response_mode":         {"query"},
		"scope":                 {strings.Join(c.scopes(), " ")},
		"state":                 {state},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"prompt":                {"select_account"},
	}
	return c.authority() + "/" + c.tenant() + "/oauth2/v2.0/authorize?" + q.Encode()
}

// ConsentFromRedirect turns an authorize-redirect error into a ConsentError
// when it is one; otherwise it returns nil.
func (c OAuthConfig) ConsentFromRedirect(code, desc string) error {
	if isConsent(code, desc) {
		return &ConsentError{Tenant: c.Tenant, ClientID: c.ClientID, Detail: strings.TrimSpace(code + ": " + firstLine(desc))}
	}
	return nil
}

// Exchange trades the authorization code for tokens.
func (c OAuthConfig) Exchange(ctx context.Context, code, redirect, verifier string) (*Token, error) {
	return c.tokenRequest(ctx, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirect},
		"code_verifier": {verifier},
		"scope":         {strings.Join(c.scopes(), " ")},
	})
}

// Refresh trades a refresh token for a new token set. Azure AD may return a
// new refresh token (rotation); the returned Token carries whichever is
// current, so callers must store it.
func (c OAuthConfig) Refresh(ctx context.Context, refreshToken string) (*Token, error) {
	tok, err := c.tokenRequest(ctx, url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"scope":         {strings.Join(c.scopes(), " ")},
	})
	if err != nil {
		return nil, err
	}
	if tok.RefreshToken == "" {
		tok.RefreshToken = refreshToken
	}
	return tok, nil
}

func (c OAuthConfig) tokenRequest(ctx context.Context, form url.Values) (*Token, error) {
	form.Set("client_id", c.ClientID)
	if c.ClientSecret != "" {
		form.Set("client_secret", c.ClientSecret)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.authority()+"/"+c.tenant()+"/oauth2/v2.0/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.httpc().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var tr struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Scope        string `json:"scope"`
		Error        string `json:"error"`
		Description  string `json:"error_description"`
	}
	_ = json.Unmarshal(body, &tr)
	if resp.StatusCode/100 != 2 || tr.AccessToken == "" {
		if isConsent(tr.Error, tr.Description) {
			return nil, &ConsentError{Tenant: c.Tenant, ClientID: c.ClientID, Detail: strings.TrimSpace(tr.Error + ": " + firstLine(tr.Description))}
		}
		return nil, &TokenError{Status: resp.StatusCode, Code: tr.Error, Description: firstLine(tr.Description)}
	}
	return &Token{
		AccessToken:  tr.AccessToken,
		RefreshToken: tr.RefreshToken,
		Expiry:       time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second),
		Scope:        tr.Scope,
	}, nil
}

// TokenError is a failed token-endpoint call (revoked or expired refresh
// token, bad client id, ...). It never contains a token.
type TokenError struct {
	Status      int
	Code        string
	Description string
}

// Error implements error.
func (e *TokenError) Error() string {
	return fmt.Sprintf("토큰 요청 실패 (%d %s): %s", e.Status, e.Code, e.Description)
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return strings.TrimSpace(s)
}

// RefreshSource is a TokenSource that keeps the access token fresh from a
// refresh token and reports every rotation through Save, so the caller can
// persist the new refresh token before the old one is gone.
type RefreshSource struct {
	Config OAuthConfig
	// Save is called with the new token set after each refresh. A failure
	// fails the call: a rotated token that cannot be stored would lock the
	// account out on the next run.
	Save func(*Token) error

	mu  sync.Mutex
	tok *Token
}

// NewRefreshSource starts from a stored token (it may hold only a refresh token).
func NewRefreshSource(cfg OAuthConfig, start *Token, save func(*Token) error) *RefreshSource {
	return &RefreshSource{Config: cfg, Save: save, tok: start}
}

// AccessToken implements TokenSource.
func (s *RefreshSource) AccessToken(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tok == nil || (s.tok.RefreshToken == "" && !s.tok.Valid()) {
		return "", ErrNoToken
	}
	if s.tok.Valid() {
		return s.tok.AccessToken, nil
	}
	nt, err := s.Config.Refresh(ctx, s.tok.RefreshToken)
	if err != nil {
		return "", err
	}
	if s.Save != nil {
		if err := s.Save(nt); err != nil {
			return "", fmt.Errorf("갱신된 토큰을 저장할 수 없습니다: %w", err)
		}
	}
	s.tok = nt
	return nt.AccessToken, nil
}

// Current returns the token set in use now.
func (s *RefreshSource) Current() *Token {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tok
}
