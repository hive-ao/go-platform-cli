// @author Seok Kyun. Choi.
// @since 2026-12-23

// Package cloudtest는 하이브 클라우드 구글 로그인 중계(/auth/google/*)의 가짜다.
// 세 CLI의 시험이 함께 쓴다. 동의 주소를 http.Get으로 열면 브라우저처럼 루프백으로
// 되돌아온다.
package cloudtest

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// Request는 클라우드가 받은 요청 하나다.
type Request struct {
	Path string
	Body map[string]any
}

// Cloud는 가짜 클라우드다. 칸은 요청을 보내기 전에 바꾼다.
type Cloud struct {
	// URL은 서버 주소다(oauthlogin.CloudURL에도 넣어 둔다).
	URL string
	// Scopes는 서비스와 크기가 받는 범위다. nil이면 "서비스:크기" 하나다.
	Scopes func(services map[string]string) []string
	// Enabled는 status가 켜졌다고 답하는 서비스다.
	Enabled []string
	// Account는 다음 로그인에서 동의하는 계정이다.
	Account string
	// Drop은 사용자가 동의 화면에서 뺀 범위다.
	Drop []string
	// Deny면 동의를 거부한다.
	Deny bool
	// Fail이 있으면 refresh가 그 상태와 코드로 거절한다.
	FailStatus int
	FailCode   string
	// Rotate면 refresh가 새 갱신 토큰을 준다.
	Rotate bool
	// RejectWebReturn이면 https return_to를 400 bad_return_to로 거절한다(옛 클라우드).
	RejectWebReturn bool

	mu       sync.Mutex
	requests []Request
	granted  map[string][]string // 계정 → 지금까지 받은 범위(include_granted_scopes)
	logins   map[string]*login
	issued   int
}

type login struct {
	returnTo, challenge, secret, ticket, account string
	scopes                                       []string
}

// New는 서버를 띄우고 oauthlogin.CloudURL을 시험 동안 그 주소로 바꾼다.
func New(t testing.TB) *Cloud {
	t.Helper()
	c := &Cloud{Account: "alice", Enabled: []string{"calendar"}, granted: map[string][]string{}, logins: map[string]*login{}}
	srv := httptest.NewServer(c)
	t.Cleanup(srv.Close)
	old := oauthlogin.CloudURL
	t.Cleanup(func() { oauthlogin.CloudURL = old })
	c.URL, oauthlogin.CloudURL = srv.URL, srv.URL
	return c
}

// Requests는 path가 받은 요청 본문이다(path가 비면 전부).
func (c *Cloud) Requests(path string) []map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []map[string]any
	for _, r := range c.requests {
		if path == "" || r.Path == path {
			out = append(out, r.Body)
		}
	}
	return out
}

// Secrets는 발급한 토큰·비밀이다. 출력에 나오면 안 된다.
func (c *Cloud) Secrets() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for _, l := range c.logins {
		out = append(out, l.secret, l.ticket)
	}
	for i := 1; i <= c.issued; i++ {
		out = append(out, fmt.Sprintf("cloud-at-%d", i), fmt.Sprintf("cloud-rt-%d", i))
	}
	return slices.DeleteFunc(out, func(s string) bool { return s == "" })
}

// DeadURL은 아무도 듣지 않는 주소다(닿지 않음 시험).
func DeadURL() string {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return srv.URL
}

// Account는 토큰이 속한 계정이다("cloud-rt-1-bob" 꼴).
func Account(token string) string { return token[strings.LastIndex(token, "-")+1:] }

// ServeHTTP implements http.Handler.
func (c *Cloud) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	body := map[string]any{}
	if r.Method == http.MethodPost {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	c.requests = append(c.requests, Request{Path: strings.TrimPrefix(r.URL.Path, "/auth/google/"), Body: body})
	str := func(k string) string { s, _ := body[k].(string); return s }
	switch r.URL.Path {
	case "/auth/google/status":
		services := map[string][]string{}
		for _, s := range c.Enabled {
			services[s] = []string{"readonly", "write"}
		}
		reply(w, 200, map[string]any{"ready": len(services) > 0, "services": services})
	case "/auth/google/start":
		services := map[string]string{}
		for k, v := range body["services"].(map[string]any) {
			services[k], _ = v.(string)
			if !slices.Contains(c.Enabled, k) {
				reply(w, 400, map[string]any{"error": "service_disabled"})
				return
			}
		}
		web := strings.HasPrefix(str("return_to"), "https://")
		if web && c.RejectWebReturn {
			reply(w, 400, map[string]any{"error": "bad_return_to"})
			return
		}
		scopes := c.scopes(services)
		id := fmt.Sprintf("login-%d", len(c.logins)+1)
		c.logins[id] = &login{returnTo: str("return_to"), challenge: str("code_challenge"), secret: "secret-" + id, account: c.Account, scopes: scopes}
		consent := "google_url"
		if web {
			consent = "login_url"
		}
		reply(w, 200, map[string]any{"login_id": id, "secret": "secret-" + id, consent: c.URL + "/consent?login_id=" + id, "scopes": scopes})
	case "/consent":
		l := c.logins[r.URL.Query().Get("login_id")]
		q := url.Values{"login_id": {r.URL.Query().Get("login_id")}}
		if c.Deny {
			q.Set("error", "denied")
		} else {
			l.ticket = "ticket-" + q.Get("login_id")
			q.Set("ticket", l.ticket)
		}
		to, err := url.Parse(l.returnTo)
		if err != nil {
			reply(w, 400, map[string]any{"error": "bad_return_to"})
			return
		}
		if to.RawQuery != "" {
			to.RawQuery += "&"
		}
		to.RawQuery += q.Encode()
		http.Redirect(w, r, to.String(), http.StatusFound)
	case "/auth/google/take":
		l := c.logins[str("login_id")]
		sum := sha256.Sum256([]byte(str("code_verifier")))
		if l == nil || str("secret") != l.secret || str("ticket") != l.ticket ||
			base64.RawURLEncoding.EncodeToString(sum[:]) != l.challenge {
			reply(w, 404, map[string]any{"error": "not_found"})
			return
		}
		delete(c.logins, str("login_id"))
		for _, s := range l.scopes {
			if !slices.Contains(c.Drop, s) && !slices.Contains(c.granted[l.account], s) {
				c.granted[l.account] = append(c.granted[l.account], s)
			}
		}
		c.issued++
		reply(w, 200, map[string]any{
			"access_token": fmt.Sprintf("cloud-at-%d-%s", c.issued, l.account), "refresh_token": fmt.Sprintf("cloud-rt-%d-%s", c.issued, l.account),
			"expires_in": 3600, "token_type": "Bearer", "scopes": c.granted[l.account],
		})
	case "/auth/google/refresh":
		if c.FailStatus != 0 {
			reply(w, c.FailStatus, map[string]any{"error": c.FailCode})
			return
		}
		account := Account(str("refresh_token"))
		c.issued++
		out := map[string]any{"access_token": fmt.Sprintf("cloud-at-%d-%s", c.issued, account), "expires_in": 3600, "token_type": "Bearer", "scopes": c.granted[account]}
		if c.Rotate {
			out["refresh_token"] = fmt.Sprintf("cloud-rt-%d-%s", c.issued, account)
		}
		reply(w, 200, out)
	default:
		reply(w, 404, map[string]any{"error": "not_found"})
	}
}

func (c *Cloud) scopes(services map[string]string) []string {
	if c.Scopes != nil {
		return c.Scopes(services)
	}
	var out []string
	for s, l := range services {
		out = append(out, s+":"+l)
	}
	slices.Sort(out)
	return out
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
