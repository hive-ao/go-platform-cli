// @author Seok Kyun. Choi.
// @since 2026-12-10
package google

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
	"sort"
	"strings"
	"sync"
	"time"
)

// 구글 OAuth 2.0 엔드포인트.
const (
	AuthEndpoint  = "https://accounts.google.com/o/oauth2/v2/auth"
	TokenEndpoint = "https://oauth2.googleapis.com/token"
)

// Token은 OAuth 토큰이다. RefreshToken이 비밀의 정본이다.
type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	TokenType    string    `json:"token_type,omitempty"`
	Expiry       time.Time `json:"expiry,omitempty"`
	// Scopes는 실제로 허락된 범위다. 응답에 없으면 비어 있다.
	Scopes []string `json:"scopes,omitempty"`
}

// Valid는 액세스 토큰이 아직 쓸 만한지(만료 1분 전까지) 알려 준다.
func (t *Token) Valid() bool {
	return t != nil && t.AccessToken != "" && (t.Expiry.IsZero() || time.Now().Add(time.Minute).Before(t.Expiry))
}

// TokenError는 토큰 엔드포인트가 거절한 응답이다(invalid_grant 등).
type TokenError struct {
	Status      int
	Code        string
	Description string
}

// Error implements error. 응답 본문의 다른 내용은 싣지 않는다.
func (e *TokenError) Error() string {
	s := fmt.Sprintf("토큰 요청이 거절됐습니다 (HTTP %d, %s)", e.Status, e.Code)
	if e.Description != "" {
		s += ": " + e.Description
	}
	return s
}

// OAuthConfig는 설치형 앱 클라이언트의 OAuth 설정이다.
type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	// AuthURL·TokenURL이 비면 구글 기본 엔드포인트다.
	AuthURL  string
	TokenURL string
	Scopes   []string
}

func (c OAuthConfig) authURL() string {
	if c.AuthURL != "" {
		return c.AuthURL
	}
	return AuthEndpoint
}

func (c OAuthConfig) tokenURL() string {
	if c.TokenURL != "" {
		return c.TokenURL
	}
	return TokenEndpoint
}

// ClientFromJSON은 구글 클라우드 콘솔에서 받는 클라이언트 JSON("installed" 또는 "web")에서
// client_id·client_secret을 꺼낸다.
func ClientFromJSON(data []byte) (id, secret string, err error) {
	var f struct {
		Installed *clientJSON `json:"installed"`
		Web       *clientJSON `json:"web"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return "", "", fmt.Errorf("OAuth 클라이언트 JSON을 해석할 수 없습니다: %w", err)
	}
	c := f.Installed
	if c == nil {
		c = f.Web
	}
	if c == nil || c.ClientID == "" {
		return "", "", errors.New("OAuth 클라이언트 JSON에 installed.client_id가 없습니다")
	}
	return c.ClientID, c.ClientSecret, nil
}

type clientJSON struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// NewPKCE는 PKCE code_verifier와 S256 code_challenge를 만든다.
func NewPKCE() (verifier, challenge string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", fmt.Errorf("PKCE 값을 만들 수 없습니다: %w", err)
	}
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

// AuthCodeURL은 동의 화면 주소다. 리프레시 토큰을 항상 받도록 access_type=offline·prompt=consent를 붙인다.
func (c OAuthConfig) AuthCodeURL(redirectURL, state, challenge string) string {
	q := url.Values{}
	q.Set("client_id", c.ClientID)
	q.Set("redirect_uri", redirectURL)
	q.Set("response_type", "code")
	q.Set("scope", strings.Join(c.Scopes, " "))
	q.Set("state", state)
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	return c.authURL() + "?" + q.Encode()
}

// Exchange는 동의 후 받은 code를 토큰으로 바꾼다.
func (c OAuthConfig) Exchange(ctx context.Context, hc *http.Client, redirectURL, code, verifier string) (*Token, error) {
	v := url.Values{}
	v.Set("grant_type", "authorization_code")
	v.Set("code", code)
	v.Set("redirect_uri", redirectURL)
	v.Set("code_verifier", verifier)
	return c.tokenRequest(ctx, hc, v)
}

// Refresh는 리프레시 토큰으로 새 액세스 토큰을 받는다. 응답에 리프레시 토큰이 없으면 입력값을 유지한다.
func (c OAuthConfig) Refresh(ctx context.Context, hc *http.Client, refreshToken string) (*Token, error) {
	v := url.Values{}
	v.Set("grant_type", "refresh_token")
	v.Set("refresh_token", refreshToken)
	tok, err := c.tokenRequest(ctx, hc, v)
	if err != nil {
		return nil, err
	}
	if tok.RefreshToken == "" {
		tok.RefreshToken = refreshToken
	}
	return tok, nil
}

func (c OAuthConfig) tokenRequest(ctx context.Context, hc *http.Client, v url.Values) (*Token, error) {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	v.Set("client_id", c.ClientID)
	if c.ClientSecret != "" {
		v.Set("client_secret", c.ClientSecret)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL(), strings.NewReader(v.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("토큰 응답을 읽을 수 없습니다: %w", err)
	}
	var r struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int64  `json:"expires_in"`
		Error        string `json:"error"`
		Description  string `json:"error_description"`
		Scope        string `json:"scope"`
	}
	if jerr := json.Unmarshal(body, &r); jerr != nil && resp.StatusCode < 400 {
		return nil, errors.New("토큰 응답을 해석할 수 없습니다")
	}
	if resp.StatusCode >= 400 || r.Error != "" {
		code := r.Error
		if code == "" {
			code = http.StatusText(resp.StatusCode)
		}
		return nil, &TokenError{Status: resp.StatusCode, Code: code, Description: r.Description}
	}
	if r.AccessToken == "" {
		return nil, errors.New("토큰 응답에 access_token이 없습니다")
	}
	tok := &Token{AccessToken: r.AccessToken, RefreshToken: r.RefreshToken, TokenType: r.TokenType, Scopes: strings.Fields(r.Scope)}
	if r.ExpiresIn > 0 {
		tok.Expiry = time.Now().Add(time.Duration(r.ExpiresIn) * time.Second)
	}
	return tok, nil
}

// RefreshSource는 리프레시 토큰에서 액세스 토큰을 받아 만료 전까지 쓰는 TokenSource다.
type RefreshSource struct {
	Config       OAuthConfig
	RefreshToken string
	HTTP         *http.Client
	// OnRefresh는 구글이 새 리프레시 토큰을 돌려줬을 때만 부른다(보통은 같은 값이라 부르지 않는다).
	OnRefresh func(*Token)

	mu     sync.Mutex
	cached *Token
}

// Token implements TokenSource.
func (s *RefreshSource) Token(ctx context.Context) (*Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cached.Valid() {
		return s.cached, nil
	}
	if s.RefreshToken == "" {
		return nil, ErrNoToken
	}
	tok, err := s.Config.Refresh(ctx, s.HTTP, s.RefreshToken)
	if err != nil {
		return nil, err
	}
	if tok.RefreshToken != s.RefreshToken {
		s.RefreshToken = tok.RefreshToken
		if s.OnRefresh != nil {
			s.OnRefresh(tok)
		}
	}
	s.cached = tok
	return tok, nil
}

// ErrNoToken은 리프레시 토큰이 없을 때(로그인 전)의 오류다.
var ErrNoToken = errors.New("로그인되어 있지 않습니다 (리프레시 토큰 없음)")

// StaticSource는 고정 액세스 토큰을 주는 TokenSource다(테스트·이미 받은 토큰).
type StaticSource string

// Token implements TokenSource.
func (s StaticSource) Token(context.Context) (*Token, error) {
	return &Token{AccessToken: string(s)}, nil
}

// Service는 동의 범위를 고르는 단위(제품)다.
type Service string

// 서비스.
const (
	SvcGmail    Service = "gmail"
	SvcChat     Service = "chat"
	SvcCalendar Service = "calendar"
	SvcDrive    Service = "drive"
	SvcKeep     Service = "keep"

	SvcDocs          Service = "docs"
	SvcSheets        Service = "sheets"
	SvcSlides        Service = "slides"
	SvcTasks         Service = "tasks"
	SvcContacts      Service = "contacts"
	SvcForms         Service = "forms"
	SvcMeet          Service = "meet"
	SvcSearchConsole Service = "searchconsole"
	SvcAds           Service = "ads" // 구글 광고 — 수준은 readonly 하나
)

// Services는 지원하는 서비스 전부다.
var Services = []Service{SvcGmail, SvcChat, SvcCalendar, SvcDrive, SvcKeep,
	SvcDocs, SvcSheets, SvcSlides, SvcTasks, SvcContacts, SvcForms, SvcMeet, SvcSearchConsole, SvcAds}

// defaultServices는 서비스를 고르지 않고 내 클라이언트로 로그인할 때의 서비스다. 나머지는 골라야 받는다.
var defaultServices = []Service{SvcGmail, SvcChat, SvcCalendar, SvcDrive, SvcKeep}

// ServiceNames는 서비스 이름을 쉼표로 이은 것이다(오류·도움말).
func ServiceNames() string {
	names := make([]string, len(Services))
	for i, s := range Services {
		names[i] = string(s)
	}
	return strings.Join(names, ", ")
}

// Level은 서비스에서 달라는 권한의 크기다. readonly·write는 ads(readonly만) 밖의 모든 서비스에 있고,
// gmail은 compose(초안·보내기만)·modify(=write), drive는 file(이 앱이 만든 파일만)이 더 있다.
type Level string

// 권한 수준.
const (
	LevelReadonly Level = "readonly"
	LevelWrite    Level = "write"
	LevelCompose  Level = "compose"
	LevelModify   Level = "modify"
	LevelFile     Level = "file"
)

const gs = "https://www.googleapis.com/auth/"

var scopeTable = map[Service]map[Level][]string{
	SvcGmail: {
		LevelReadonly: {gs + "gmail.readonly"},
		LevelCompose:  {gs + "gmail.readonly", gs + "gmail.compose"},
		LevelModify:   {gs + "gmail.modify"},
		LevelWrite:    {gs + "gmail.modify"},
	},
	SvcChat: {
		LevelReadonly: {gs + "chat.spaces.readonly", gs + "chat.messages.readonly", gs + "chat.memberships.readonly"},
		LevelWrite:    {gs + "chat.spaces", gs + "chat.messages", gs + "chat.memberships"},
	},
	SvcCalendar: {
		LevelReadonly: {gs + "calendar.readonly"},
		LevelWrite:    {gs + "calendar"},
	},
	SvcDrive: {
		LevelReadonly: {gs + "drive.readonly"},
		LevelFile:     {gs + "drive.file"},
		LevelWrite:    {gs + "drive"},
	},
	SvcKeep: {
		LevelReadonly: {gs + "keep.readonly"},
		LevelWrite:    {gs + "keep"},
	},
	SvcDocs:     readWrite("documents"),
	SvcSheets:   readWrite("spreadsheets"),
	SvcSlides:   readWrite("presentations"),
	SvcTasks:    readWrite("tasks"),
	SvcContacts: readWrite("contacts"),
	SvcForms: {
		LevelReadonly: {gs + "forms.body.readonly", gs + "forms.responses.readonly"},
		LevelWrite:    {gs + "forms.body", gs + "forms.responses.readonly"},
	},
	SvcMeet: {
		LevelReadonly: {gs + "meetings.space.readonly"},
		LevelWrite:    {gs + "meetings.space.readonly", gs + "meetings.space.created"},
	},
	SvcSearchConsole: readWrite("webmasters"),
	// 구글 범위 adwords는 읽기·쓰기를 가르지 않는다. readonly는 "조회만 한다"는 뜻이다(ads.go).
	SvcAds: {LevelReadonly: {gs + "adwords"}},
}

// readWrite는 "<name>.readonly"와 "<name>" 두 범위를 가진 서비스의 표다.
func readWrite(name string) map[Level][]string {
	return map[Level][]string{LevelReadonly: {gs + name + ".readonly"}, LevelWrite: {gs + name}}
}

// ParseService는 이름을 Service로 바꾼다.
func ParseService(s string) (Service, error) {
	for _, v := range Services {
		if string(v) == s {
			return v, nil
		}
	}
	return "", fmt.Errorf("알 수 없는 서비스 %q (%s 중 하나)", s, ServiceNames())
}

// DefaultProfile은 지메일·챗·캘린더·드라이브·킵을 write 수준으로 담은 프로필이다.
func DefaultProfile() map[Service]Level {
	p := map[Service]Level{}
	for _, s := range defaultServices {
		p[s] = LevelWrite
	}
	return p
}

// ScopesFor는 프로필(서비스 → 수준)에 해당하는 OAuth 범위를 중복 없이 정렬해 돌려준다.
// 프로필이 비면 오류다.
func ScopesFor(profile map[Service]Level) ([]string, error) {
	if len(profile) == 0 {
		return nil, errors.New("동의할 서비스가 하나도 없습니다")
	}
	set := map[string]bool{}
	for svc, lvl := range profile {
		levels, ok := scopeTable[svc]
		if !ok {
			return nil, fmt.Errorf("알 수 없는 서비스 %q", svc)
		}
		scopes, ok := levels[lvl]
		if !ok {
			var have []string
			for l := range levels {
				have = append(have, string(l))
			}
			sort.Strings(have)
			return nil, fmt.Errorf("%s에는 수준 %q이(가) 없습니다 (%s)", svc, lvl, strings.Join(have, ", "))
		}
		for _, s := range scopes {
			set[s] = true
		}
	}
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out, nil
}

// ProfileFromScopes는 허락된 범위가 덮는 서비스별 가장 큰 수준이다. 다시 동의를 받을 때
// 이미 받은 권한을 요청에 더해 잃지 않게 한다.
func ProfileFromScopes(scopes []string) map[Service]Level {
	have := map[string]bool{}
	for _, s := range scopes {
		have[s] = true
	}
	p := map[Service]Level{}
	for svc, levels := range scopeTable {
	next:
		for _, l := range []Level{LevelWrite, LevelModify, LevelCompose, LevelFile, LevelReadonly} {
			want, ok := levels[l]
			if !ok {
				continue
			}
			for _, s := range want {
				if !have[s] {
					continue next
				}
			}
			p[svc] = l
			break
		}
	}
	return p
}

// MissingScopes는 요청했지만 허락되지 않은 범위다. 허락된 것을 모르면(granted가 비면) 없다.
func MissingScopes(requested, granted []string) []string {
	if len(granted) == 0 {
		return nil
	}
	have := map[string]bool{}
	for _, s := range granted {
		have[s] = true
	}
	var out []string
	for _, s := range requested {
		if !have[s] {
			out = append(out, s)
		}
	}
	return out
}
