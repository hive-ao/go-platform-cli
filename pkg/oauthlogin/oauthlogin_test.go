// @author Seok Kyun. Choi.
// @since 2026-12-22

package oauthlogin

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// server는 토큰 엔드포인트 응답을 차례로 내는 가짜 OAuth 서버다.
func server(t *testing.T, tokenReplies ...string) (Client, *[]url.Values) {
	t.Helper()
	var mu sync.Mutex
	var forms []url.Values
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		_ = r.ParseForm()
		forms = append(forms, r.PostForm)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/device" {
			_, _ = io.WriteString(w, `{"device_code":"dc","user_code":"AB-12","verification_uri":"https://example.test/device","interval":5,"expires_in":900}`)
			return
		}
		reply := tokenReplies[min(n, len(tokenReplies)-1)]
		n++
		if strings.HasPrefix(reply, "400 ") {
			w.WriteHeader(http.StatusBadRequest)
			reply = reply[4:]
		}
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return Client{ClientID: "cid", Endpoint: Endpoint{DeviceCodeURL: srv.URL + "/device", AuthURL: srv.URL + "/authorize", TokenURL: srv.URL + "/token"}}, &forms
}

const okToken = `{"access_token":"AT1","refresh_token":"RT1","expires_in":28800}`

func TestDevicePolling(t *testing.T) {
	c, forms := server(t,
		`{"error":"authorization_pending"}`,
		`400 {"error":"slow_down"}`,
		okToken)
	var waits []time.Duration
	c.Sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	var shown DeviceCode
	tok, err := c.Device(t.Context(), []string{"repo", "read:org"}, func(d DeviceCode) { shown = d })
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "AT1" || tok.RefreshToken != "RT1" || tok.ExpiresAt.Before(time.Now().Add(7*time.Hour)) {
		t.Errorf("token = %+v", tok)
	}
	if shown.UserCode != "AB-12" || shown.VerificationURI != "https://example.test/device" {
		t.Errorf("shown = %+v", shown)
	}
	if want := []time.Duration{5 * time.Second, 5 * time.Second, 10 * time.Second}; !slices.Equal(waits, want) {
		t.Errorf("waits = %v, want %v", waits, want)
	}
	if got := (*forms)[0].Get("scope"); got != "repo read:org" {
		t.Errorf("scope = %q", got)
	}
	for _, f := range *forms {
		if f.Has("client_secret") || f.Get("client_id") != "cid" {
			t.Errorf("form = %v", f)
		}
	}
}

func TestDeviceRejected(t *testing.T) {
	for code, want := range map[string]string{
		"expired_token":        "만료",
		"access_denied":        "거절",
		"device_flow_disabled": "Device Flow",
	} {
		c, forms := server(t, `{"error":"`+code+`"}`)
		c.Sleep = func(context.Context, time.Duration) error { return nil }
		_, err := c.Device(t.Context(), nil, func(DeviceCode) {})
		var oe *Error
		if !errors.As(err, &oe) || oe.Code != code || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v", code, err)
		}
		if len(*forms) != 2 {
			t.Errorf("%s: requests = %d, want 2", code, len(*forms))
		}
	}
}

func TestErrorHidesBody(t *testing.T) {
	c, _ := server(t, `400 {"error":"bad_refresh_token","error_description":"gone","refresh_token":"SECRET"}`)
	_, err := c.Refresh(t.Context(), "RT-SECRET")
	if err == nil || strings.Contains(err.Error(), "SECRET") || !strings.Contains(err.Error(), "bad_refresh_token") {
		t.Errorf("err = %v", err)
	}
	c, _ = server(t, `access_token=SECRET`)
	if _, err := c.Refresh(t.Context(), "r"); err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Errorf("err = %v", err)
	}
}

// 기본 전송을 바꿔 본문을 찍는 CLI에서도 이 패키지의 요청은 거기를 지나지 않는다.
func TestOwnTransport(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = roundTrip(func(*http.Request) (*http.Response, error) {
		t.Error("http.DefaultTransport used")
		return nil, errors.New("no")
	})
	c, _ := server(t, okToken)
	if _, err := c.Refresh(t.Context(), "r"); err != nil {
		t.Fatal(err)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPKCE(t *testing.T) {
	c, forms := server(t, okToken)
	var challenge, redirect string
	tok, err := c.PKCE(t.Context(), PKCEOptions{ListenAddr: "127.0.0.1:0", Path: "/callback", Scopes: []string{"api"},
		AuthParams: url.Values{"prompt": {"consent"}, "state": {"fixed"}},
		Open: func(authURL string) {
			u, _ := url.Parse(authURL)
			q := u.Query()
			challenge, redirect = q.Get("code_challenge"), q.Get("redirect_uri")
			if q.Get("prompt") != "consent" || q.Get("state") == "fixed" {
				t.Errorf("auth params: %s", authURL)
			}
			if q.Get("code_challenge_method") != "S256" || q.Get("client_id") != "cid" || q.Has("client_secret") {
				t.Errorf("auth url = %s", authURL)
			}
			go func() {
				// state가 다른 요청은 무시된다.
				for _, state := range []string{"wrong", q.Get("state")} {
					res, err := http.Get(redirect + "?" + url.Values{"code": {"the-code"}, "state": {state}}.Encode())
					if err == nil {
						res.Body.Close()
					}
				}
			}()
		}})
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "AT1" || len(*forms) != 1 {
		t.Fatalf("token = %+v, forms = %v", tok, *forms)
	}
	f := (*forms)[0]
	sum := sha256.Sum256([]byte(f.Get("code_verifier")))
	if base64.RawURLEncoding.EncodeToString(sum[:]) != challenge {
		t.Error("code_verifier does not match code_challenge")
	}
	if f.Get("code") != "the-code" || f.Get("redirect_uri") != redirect || f.Has("client_secret") {
		t.Errorf("exchange = %v", f)
	}
}

func TestClientSecretOnlyWhenSet(t *testing.T) {
	c, forms := server(t, okToken)
	c.ClientSecret = "sec"
	if _, err := c.Refresh(t.Context(), "r"); err != nil {
		t.Fatal(err)
	}
	if (*forms)[0].Get("client_secret") != "sec" {
		t.Errorf("form = %v", (*forms)[0])
	}
}

func TestPKCEDeniedAndPortBusy(t *testing.T) {
	c, forms := server(t, okToken)
	_, err := c.PKCE(t.Context(), PKCEOptions{ListenAddr: "127.0.0.1:0", Path: "/callback", Open: func(authURL string) {
		u, _ := url.Parse(authURL)
		go func() {
			res, err := http.Get(u.Query().Get("redirect_uri") + "?error=access_denied&state=" + url.QueryEscape(u.Query().Get("state")))
			if err == nil {
				res.Body.Close()
			}
		}()
	}})
	if err == nil || !strings.Contains(err.Error(), "access_denied") || len(*forms) != 0 {
		t.Errorf("err = %v, forms = %v", err, *forms)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, err = c.PKCE(t.Context(), PKCEOptions{ListenAddr: ln.Addr().String(), Path: "/callback", Open: func(string) { t.Error("opened") }})
	if err == nil || !strings.Contains(err.Error(), ln.Addr().String()) {
		t.Errorf("err = %v", err)
	}
}

func TestFreshRefreshesOnce(t *testing.T) {
	var refreshes atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		refreshes.Add(1)
		time.Sleep(100 * time.Millisecond)
		_, _ = io.WriteString(w, `{"access_token":"AT2","refresh_token":"RT2","expires_in":28800}`)
	}))
	t.Cleanup(srv.Close)
	f := File{Path: filepath.Join(t.TempDir(), "tokens", "default.json")}
	if err := f.Save(Stored{AccessToken: "AT1", RefreshToken: "RT1", ExpiresAt: time.Now().Add(-time.Hour), ClientID: "cid"}); err != nil {
		t.Fatal(err)
	}
	client := func(s Stored) (Client, error) {
		return Client{ClientID: s.ClientID, Endpoint: Endpoint{TokenURL: srv.URL}}, nil
	}

	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			s, err := f.Fresh(context.Background(), client)
			if err != nil || s.AccessToken != "AT2" {
				t.Errorf("Fresh = %+v, %v", s, err)
			}
		})
	}
	wg.Wait()
	if n := refreshes.Load(); n != 1 {
		t.Errorf("refreshes = %d, want 1", n)
	}
	info, err := os.Stat(f.Path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v", info.Mode(), err)
	}
	if s, _ := f.Load(); s.RefreshToken != "RT2" || s.ClientID != "cid" {
		t.Errorf("stored = %+v", s)
	}
}

func TestNoToken(t *testing.T) {
	f := File{Path: filepath.Join(t.TempDir(), "none.json")}
	if _, err := f.Rotate(t.Context(), nil); !errors.Is(err, ErrNoToken) {
		t.Errorf("err = %v", err)
	}
	if _, err := os.Stat(f.Path + ".lock"); err == nil {
		t.Error("lock file created without a login")
	}
}
