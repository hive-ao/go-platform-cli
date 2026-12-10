// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/login"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/tokenstore"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

func statusOf(t *testing.T, args ...string) map[string]any {
	t.Helper()
	out, _, err := run(t, append([]string{"--agent", "auth", "status"}, args...)...)
	if err != nil {
		t.Fatal(err)
	}
	_, d := envelope(t, out)
	return d
}

func TestAuthStatusNoConfigNoNetwork(t *testing.T) {
	isolate(t)
	neverConnect(t)
	d := statusOf(t)
	if d["loggedIn"] != false || d["tenant"] != "common" || d["profile"] != "default" || d["refreshTokenRotated"] != false {
		t.Fatalf("%v", d)
	}
}

func TestAuthStatusFromConfigSeedAndExportHideNothingElse(t *testing.T) {
	isolate(t)
	t.Setenv("M365_CLI_CONFIG_DATA", "default:\n  client_id: cid\n  tenant: contoso\nauth:\n  refresh_token: SEED-TOKEN\n")
	d := statusOf(t)
	if d["loggedIn"] != true || d["clientId"] != "cid" || d["tenant"] != "contoso" || d["configFromEnv"] != true {
		t.Fatalf("%v", d)
	}
	if b, _ := json.Marshal(d); strings.Contains(string(b), "SEED-TOKEN") {
		t.Fatal("status must not print the refresh token")
	}
	out, _, err := run(t, "--agent", "auth", "export")
	if err != nil || !strings.Contains(out, "SEED-TOKEN") {
		t.Fatalf("export: %v %s", err, out)
	}
	if _, _, err := run(t, "--agent", "config", "show"); err != nil {
		t.Fatal(err)
	} else if o, _, _ := run(t, "--agent", "config", "show"); strings.Contains(o, "SEED-TOKEN") {
		t.Fatal("config show leaked the token")
	}
}

func TestExportWithoutTokenFails(t *testing.T) {
	isolate(t)
	if _, _, err := run(t, "auth", "export"); err == nil || cliutil.ExitCode(err) != 2 {
		t.Fatalf("%v", err)
	}
}

func fakeAAD(t *testing.T, h func(form url.Values, w http.ResponseWriter)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		f, _ := url.ParseQuery(string(b))
		w.Header().Set("Content-Type", "application/json")
		h(f, w)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// With the real NewClient, a rotated refresh token must reach the token file
// before the call returns, and the next run must use it, not the config seed.
func TestRotatedRefreshTokenIsStoredAndPreferredOverSeed(t *testing.T) {
	dir := isolate(t)
	var lastRT atomic.Value
	aad := fakeAAD(t, func(f url.Values, w http.ResponseWriter) {
		lastRT.Store(f.Get("refresh_token"))
		_, _ = io.WriteString(w, `{"access_token":"A","refresh_token":"ROTATED","expires_in":3600}`)
	})
	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer A" {
			w.WriteHeader(401)
			return
		}
		_, _ = io.WriteString(w, `{"value":[]}`)
	}))
	t.Cleanup(graph.Close)
	t.Setenv("M365_CLI_CONFIG_DATA", "default:\n  client_id: cid\n  tenant: contoso\nauth:\n  refresh_token: SEED\n")

	orig := cliutil.NewClient
	t.Cleanup(func() { cliutil.NewClient = orig })
	cliutil.NewClient = func(ctx context.Context, cfg *config.Config) (*msgraph.Client, error) {
		// the real client wiring, with the Azure endpoint swapped for the fake
		oc, err := cliutil.OAuth(cfg)
		if err != nil {
			return nil, err
		}
		oc.Authority = aad.URL
		path, _ := cfg.TokenPath()
		file := tokenstore.File{Path: path}
		stored, _ := file.Load()
		start, seed := cliutil.StartToken(cfg, stored)
		src := msgraph.NewRefreshSource(oc, start, func(tk *msgraph.Token) error { return file.Save(&tokenstore.Stored{Token: *tk, Seed: seed}) })
		return msgraph.NewClient(msgraph.Options{Endpoint: graph.URL, Tokens: src})
	}

	if _, _, err := run(t, "--agent", "mail", "folders"); err != nil {
		t.Fatal(err)
	}
	if lastRT.Load() != "SEED" {
		t.Fatalf("first refresh used %v", lastRT.Load())
	}
	b, err := os.ReadFile(filepath.Join(dir, "token.json"))
	if err != nil || !strings.Contains(string(b), "ROTATED") {
		t.Fatalf("token file: %v %s", err, b)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "token.json")); fi.Mode().Perm() != 0o600 {
		t.Fatalf("token file mode %v", fi.Mode())
	}
	d := statusOf(t)
	if d["refreshTokenRotated"] != true {
		t.Fatalf("status must report the rotation: %v", d)
	}
	if out, _, err := run(t, "--agent", "auth", "export"); err != nil || !strings.Contains(out, "ROTATED") || strings.Contains(out, "SEED") {
		t.Fatalf("export must hand back the rotated token: %v %s", err, out)
	}
	// a newer token imported into the config (different seed) wins again
	t.Setenv("M365_CLI_CONFIG_DATA", "default:\n  client_id: cid\n  tenant: contoso\nauth:\n  refresh_token: SEED2\n")
	if d := statusOf(t); d["refreshTokenRotated"] != false {
		t.Fatalf("new seed must reset rotation: %v", d)
	}
	if _, _, err := run(t, "--agent", "mail", "folders"); err != nil || lastRT.Load() != "SEED2" {
		t.Fatalf("second run used %v (%v)", lastRT.Load(), err)
	}
}

func TestNoLoginMeansAuthError(t *testing.T) {
	isolate(t)
	t.Setenv("M365_CLI_CLIENT_ID", "cid")
	_, _, err := run(t, "mail", "folders")
	if err == nil || cliutil.ExitCode(err) != 2 || !strings.Contains(cliutil.HumanMessage(err), "auth login") {
		t.Fatalf("%v", err)
	}
	t.Setenv("M365_CLI_CLIENT_ID", "")
	_, _, err = run(t, "mail", "folders")
	if err == nil || cliutil.ExitCode(err) != 3 || !strings.Contains(err.Error(), "클라이언트 ID") {
		t.Fatalf("missing client id: %v", err)
	}
}

func TestConsentErrorIsGuidanceNotRawAADSTS(t *testing.T) {
	isolate(t)
	aad := fakeAAD(t, func(_ url.Values, w http.ResponseWriter) {
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `{"error":"invalid_grant","error_description":"AADSTS65001: not consented\r\nTrace ID: abc"}`)
	})
	oc := msgraph.OAuthConfig{ClientID: "cid", Tenant: "contoso", Authority: aad.URL}
	_, err := oc.Refresh(context.Background(), "R")
	msg := cliutil.HumanMessage(err)
	if cliutil.ExitCode(err) != 2 || !strings.Contains(msg, "관리자") || strings.Contains(msg, "auth login") {
		t.Fatalf("exit %d msg %s", cliutil.ExitCode(err), msg)
	}
}

func TestConfigInitRefusesWhenConfigComesFromEnv(t *testing.T) {
	dir := isolate(t)
	if _, _, err := run(t, "--agent", "config", "init", "--client-id", "cid", "--tenant", "contoso"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil || !strings.Contains(string(b), "client_id: cid") {
		t.Fatalf("%v %s", err, b)
	}
	t.Setenv("M365_CLI_CONFIG_DATA", "default:\n  client_id: x\n")
	os.Remove(filepath.Join(dir, "config.yaml"))
	_, _, err = run(t, "config", "init", "--client-id", "cid")
	if err == nil || cliutil.ExitCode(err) != 3 || !strings.Contains(err.Error(), "M365_CLI_CONFIG_DATA") {
		t.Fatalf("%v", err)
	}
	if _, serr := os.Stat(filepath.Join(dir, "config.yaml")); serr == nil {
		t.Fatal("config.yaml must not be written")
	}
}

func TestBrokenConfigDataDoesNotLeakValues(t *testing.T) {
	isolate(t)
	t.Setenv("M365_CLI_CONFIG_DATA", "default:\n  client_secret: SUPER-SECRET\n  : [bad\n")
	_, _, err := run(t, "auth", "status")
	if err == nil || strings.Contains(err.Error(), "SUPER-SECRET") || !strings.Contains(err.Error(), "M365_CLI_CONFIG_DATA") {
		t.Fatalf("%v", err)
	}
}

func TestEnvOverridesAndFlags(t *testing.T) {
	isolate(t)
	t.Setenv("M365_CLI_CONFIG_DATA", "default:\n  client_id: fromdata\n  tenant: t1\n  profile: p1\n")
	t.Setenv("M365_CLI_TENANT", "t2")
	d := statusOf(t)
	if d["clientId"] != "fromdata" || d["tenant"] != "t2" || d["profile"] != "p1" {
		t.Fatalf("env override: %v", d)
	}
	d = statusOf(t, "--tenant", "t3", "--profile", "p2")
	if d["tenant"] != "t3" || d["profile"] != "p2" || !strings.HasSuffix(d["tokenFile"].(string), "token-p2.json") {
		t.Fatalf("flags: %v", d)
	}
	if _, _, err := run(t, "auth", "status", "--profile", "bad name!"); err == nil || cliutil.ExitCode(err) != 3 {
		t.Fatalf("bad profile: %v", err)
	}
}

func TestLogoutRemovesTokenFile(t *testing.T) {
	dir := isolate(t)
	_ = tokenstore.File{Path: filepath.Join(dir, "token.json")}.Save(&tokenstore.Stored{Token: msgraph.Token{RefreshToken: "R"}})
	out, _, err := run(t, "--agent", "auth", "logout")
	if err != nil || !strings.Contains(out, `"removed": "true"`) {
		t.Fatalf("%v %s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "token.json")); err == nil {
		t.Fatal("token file still there")
	}
}

func TestLoginFlowWithPKCE(t *testing.T) {
	var gotVerifier, gotChallenge string
	aad := fakeAAD(t, func(f url.Values, w http.ResponseWriter) {
		gotVerifier = f.Get("code_verifier")
		if f.Get("code") != "THECODE" {
			w.WriteHeader(400)
			return
		}
		_, _ = io.WriteString(w, `{"access_token":"A","refresh_token":"R","expires_in":3600}`)
	})
	oc := msgraph.OAuthConfig{ClientID: "cid", Tenant: "contoso", Authority: aad.URL}
	open := func(raw string) error {
		u, _ := url.Parse(raw)
		q := u.Query()
		gotChallenge = q.Get("code_challenge")
		go func() { // the "browser": consent, then follow the redirect with a code
			resp, err := http.Get(q.Get("redirect_uri") + "/?code=THECODE&state=" + q.Get("state"))
			if err == nil {
				resp.Body.Close()
			}
		}()
		return nil
	}
	tok, err := login.Login(context.Background(), oc, login.Options{OpenBrowser: open, Timeout: 10 * time.Second})
	if err != nil || tok.RefreshToken != "R" {
		t.Fatalf("%+v %v", tok, err)
	}
	if gotVerifier == "" || gotChallenge == "" || gotChallenge == gotVerifier {
		t.Fatalf("pkce: %q %q", gotVerifier, gotChallenge)
	}
}

func TestLoginRejectsWrongStateAndMapsConsent(t *testing.T) {
	oc := msgraph.OAuthConfig{ClientID: "cid", Tenant: "contoso", Authority: "http://127.0.0.1:1"}
	browser := func(query func(state string) string) func(string) error {
		return func(raw string) error {
			u, _ := url.Parse(raw)
			go func() {
				resp, err := http.Get(u.Query().Get("redirect_uri") + "/?" + query(u.Query().Get("state")))
				if err == nil {
					resp.Body.Close()
				}
			}()
			return nil
		}
	}
	_, err := login.Login(context.Background(), oc, login.Options{Timeout: 5 * time.Second,
		OpenBrowser: browser(func(string) string { return "code=C&state=WRONG" })})
	if err == nil || !strings.Contains(err.Error(), "state") {
		t.Fatalf("%v", err)
	}
	_, err = login.Login(context.Background(), oc, login.Options{Timeout: 5 * time.Second,
		OpenBrowser: browser(func(s string) string {
			return "error=access_denied&error_description=" + url.QueryEscape("AADSTS90094: admin consent needed") + "&state=" + s
		})})
	if err == nil || !strings.Contains(err.Error(), "관리자") || cliutil.ExitCode(err) != 2 {
		t.Fatalf("consent from redirect: %v", err)
	}
	if _, err := login.Login(context.Background(), oc, login.Options{Timeout: 50 * time.Millisecond}); err == nil {
		t.Fatal("must time out")
	}
}
