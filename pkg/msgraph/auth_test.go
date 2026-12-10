// @author Seok Kyun. Choi.
// @since 2026-12-10
package msgraph

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func fakeAAD(t *testing.T, h func(form url.Values, w http.ResponseWriter)) OAuthConfig {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/contoso/oauth2/v2.0/token" {
			t.Errorf("token path: %s", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		form, _ := url.ParseQuery(string(b))
		w.Header().Set("Content-Type", "application/json")
		h(form, w)
	}))
	t.Cleanup(srv.Close)
	return OAuthConfig{ClientID: "cid", Tenant: "contoso", Authority: srv.URL}
}

func TestAuthURLHasPKCEAndScopes(t *testing.T) {
	v, ch, err := NewPKCE()
	if err != nil || len(v) < 43 || ch == v {
		t.Fatalf("pkce: %q %q %v", v, ch, err)
	}
	u, _ := url.Parse(OAuthConfig{ClientID: "cid", Tenant: "contoso"}.AuthURL("http://localhost:1234", "st", ch))
	q := u.Query()
	if u.Path != "/contoso/oauth2/v2.0/authorize" || q.Get("code_challenge") != ch || q.Get("code_challenge_method") != "S256" ||
		q.Get("client_id") != "cid" || q.Get("redirect_uri") != "http://localhost:1234" || !strings.Contains(q.Get("scope"), "offline_access") {
		t.Fatalf("url: %s", u)
	}
}

func TestExchangeSendsVerifierNoSecret(t *testing.T) {
	cfg := fakeAAD(t, func(f url.Values, w http.ResponseWriter) {
		if f.Get("grant_type") != "authorization_code" || f.Get("code") != "C" || f.Get("code_verifier") != "V" || f.Get("client_secret") != "" {
			t.Errorf("form: %v", f)
		}
		_, _ = io.WriteString(w, `{"access_token":"A","refresh_token":"R","expires_in":3600,"scope":"x"}`)
	})
	tok, err := cfg.Exchange(context.Background(), "C", "http://localhost:1", "V")
	if err != nil || tok.AccessToken != "A" || tok.RefreshToken != "R" || !tok.Valid() {
		t.Fatalf("%+v %v", tok, err)
	}
}

func TestConsentErrorsBecomeGuidance(t *testing.T) {
	cfg := fakeAAD(t, func(_ url.Values, w http.ResponseWriter) {
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `{"error":"invalid_grant","error_description":"AADSTS65001: The user or administrator has not consented.\r\nTrace ID: x"}`)
	})
	_, err := cfg.Refresh(context.Background(), "R")
	var ce *ConsentError
	if !errors.As(err, &ce) || KindOf(err) != KindAuth {
		t.Fatalf("want ConsentError, got %v", err)
	}
	if !strings.Contains(err.Error(), "관리자") || !strings.Contains(err.Error(), "adminconsent?client_id=cid") || strings.Contains(err.Error(), "Trace ID") {
		t.Fatalf("message: %v", err)
	}
	if e := cfg.ConsentFromRedirect("access_denied", "AADSTS90094: admin needs to grant"); e == nil {
		t.Fatal("redirect consent error not detected")
	}
	if e := cfg.ConsentFromRedirect("access_denied", "the user said no"); e != nil {
		t.Fatalf("plain denial is not a consent error: %v", e)
	}
}

func TestOtherTokenErrorKeepsCode(t *testing.T) {
	cfg := fakeAAD(t, func(_ url.Values, w http.ResponseWriter) {
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `{"error":"invalid_grant","error_description":"AADSTS70008: expired"}`)
	})
	_, err := cfg.Refresh(context.Background(), "R")
	var te *TokenError
	if !errors.As(err, &te) || te.Code != "invalid_grant" {
		t.Fatalf("%v", err)
	}
}

func TestRefreshSourceRotatesAndSaves(t *testing.T) {
	calls := 0
	cfg := fakeAAD(t, func(f url.Values, w http.ResponseWriter) {
		calls++
		if f.Get("refresh_token") != "R1" {
			t.Errorf("refresh with %s", f.Get("refresh_token"))
		}
		_, _ = io.WriteString(w, `{"access_token":"A2","refresh_token":"R2","expires_in":3600}`)
	})
	var saved *Token
	src := NewRefreshSource(cfg, &Token{RefreshToken: "R1"}, func(tk *Token) error { saved = tk; return nil })
	for i := 0; i < 2; i++ {
		a, err := src.AccessToken(context.Background())
		if err != nil || a != "A2" {
			t.Fatalf("%q %v", a, err)
		}
	}
	if calls != 1 || saved == nil || saved.RefreshToken != "R2" || src.Current().RefreshToken != "R2" {
		t.Fatalf("calls=%d saved=%+v", calls, saved)
	}
}

func TestRefreshSourceKeepsOldRefreshTokenWhenNotRotated(t *testing.T) {
	cfg := fakeAAD(t, func(_ url.Values, w http.ResponseWriter) {
		_, _ = io.WriteString(w, `{"access_token":"A","expires_in":3600}`)
	})
	src := NewRefreshSource(cfg, &Token{RefreshToken: "R1"}, nil)
	if _, err := src.AccessToken(context.Background()); err != nil || src.Current().RefreshToken != "R1" {
		t.Fatalf("%v %+v", err, src.Current())
	}
}

func TestRefreshSourceSaveFailureFails(t *testing.T) {
	cfg := fakeAAD(t, func(_ url.Values, w http.ResponseWriter) {
		_, _ = io.WriteString(w, `{"access_token":"A","refresh_token":"R2","expires_in":3600}`)
	})
	src := NewRefreshSource(cfg, &Token{RefreshToken: "R1"}, func(*Token) error { return errors.New("disk full") })
	if _, err := src.AccessToken(context.Background()); err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("%v", err)
	}
}

func TestRefreshSourceNoToken(t *testing.T) {
	if _, err := NewRefreshSource(OAuthConfig{}, nil, nil).AccessToken(context.Background()); !errors.Is(err, ErrNoToken) {
		t.Fatalf("%v", err)
	}
	valid := &Token{AccessToken: "A", Expiry: time.Now().Add(time.Hour)}
	if a, err := NewRefreshSource(OAuthConfig{}, valid, nil).AccessToken(context.Background()); err != nil || a != "A" {
		t.Fatalf("%q %v", a, err)
	}
}
