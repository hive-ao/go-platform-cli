// @author Seok Kyun. Choi.
// @since 2026-10-09
package login

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

type memStore struct{ tok *oauth2.Token }

func (m *memStore) Save(_ context.Context, t *oauth2.Token) error { m.tok = t; return nil }

func secretJSON(tokenURI string) []byte {
	return []byte(fmt.Sprintf(`{"installed":{"client_id":"cid","client_secret":"sec","auth_uri":"https://accounts.example/auth","token_uri":%q,"redirect_uris":["http://localhost"]}}`, tokenURI))
}

func tokenServer(t *testing.T, refresh string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("code") != "the-code" || r.Form.Get("grant_type") != "authorization_code" {
			http.Error(w, `{"error":"invalid_grant"}`, 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "refresh_token": refresh, "token_type": "Bearer", "expires_in": 3600})
	}))
}

// fakeBrowser follows what the user would do: read redirect_uri/state from
// the consent URL and hit the redirect with the given code.
func fakeBrowser(code string, wrongState bool) func(string) error {
	return func(consent string) error {
		u, err := url.Parse(consent)
		if err != nil {
			return err
		}
		q := u.Query()
		if q.Get("access_type") != "offline" || q.Get("prompt") != "consent" || !strings.Contains(q.Get("scope"), "youtube.upload") {
			return fmt.Errorf("consent URL lacks offline/consent/scope: %s", consent)
		}
		state := q.Get("state")
		if wrongState {
			state = "forged"
		}
		go func() {
			resp, err := http.Get(q.Get("redirect_uri") + "/?code=" + code + "&state=" + state)
			if err == nil {
				resp.Body.Close()
			}
		}()
		return nil
	}
}

func TestLoginSavesTokenWithRefresh(t *testing.T) {
	ts := tokenServer(t, "rt")
	defer ts.Close()
	st := &memStore{}
	var out strings.Builder
	tok, err := Login(context.Background(), secretJSON(ts.URL), st, Options{Out: &out, OpenBrowser: fakeBrowser("the-code", false), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if st.tok == nil || st.tok.RefreshToken != "rt" || tok.AccessToken != "at" {
		t.Fatalf("saved token: %+v", st.tok)
	}
	if !strings.Contains(out.String(), "accounts.example/auth") {
		t.Fatalf("consent URL not printed: %s", out.String())
	}
}

func TestLoginRejectsForgedStateAndMissingRefresh(t *testing.T) {
	ts := tokenServer(t, "rt")
	defer ts.Close()
	st := &memStore{}
	if _, err := Login(context.Background(), secretJSON(ts.URL), st, Options{OpenBrowser: fakeBrowser("the-code", true), Timeout: 5 * time.Second}); err == nil || !strings.Contains(err.Error(), "state") {
		t.Fatalf("forged state must fail, got %v", err)
	}
	if st.tok != nil {
		t.Fatal("no token may be saved on failure")
	}

	noRefresh := tokenServer(t, "")
	defer noRefresh.Close()
	if _, err := Login(context.Background(), secretJSON(noRefresh.URL), st, Options{OpenBrowser: fakeBrowser("the-code", false), Timeout: 5 * time.Second}); err == nil || !strings.Contains(err.Error(), "리프레시") {
		t.Fatalf("missing refresh token must fail, got %v", err)
	}
	if st.tok != nil {
		t.Fatal("token without refresh must not be saved")
	}
}

func TestWaitForCodeDeniedAndTimeout(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go func() {
		time.Sleep(50 * time.Millisecond)
		if resp, err := http.Get("http://" + ln.Addr().String() + "/favicon.ico"); err == nil {
			resp.Body.Close()
		}
		if resp, err := http.Get("http://" + ln.Addr().String() + "/?error=access_denied&state=s"); err == nil {
			resp.Body.Close()
		}
	}()
	if _, err := waitForCode(context.Background(), ln, "s"); err == nil || !strings.Contains(err.Error(), "access_denied") {
		t.Fatalf("denied: %v", err)
	}

	ln2, _ := net.Listen("tcp", "127.0.0.1:0")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := waitForCode(ctx, ln2, "s"); err == nil || !strings.Contains(err.Error(), "시간이 초과") {
		t.Fatalf("timeout: %v", err)
	}
}
