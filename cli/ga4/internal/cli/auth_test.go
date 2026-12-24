// @author Seok Kyun. Choi.
// @since 2026-12-23
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/auth"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin/cloudtest"
)

// toFake sends every request made with the context's HTTP client to the fake API.
type toFake struct{ to *url.URL }

func (f toFake) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host, req.Host = f.to.Scheme, f.to.Host, ""
	return http.DefaultTransport.RoundTrip(req)
}

type env struct {
	t       *testing.T
	home    string
	cloud   *cloudtest.Cloud
	api     *url.URL
	bearers []string
	paths   []string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{t: t, home: t.TempDir()}
	t.Setenv("HOME", e.home)
	for _, k := range []string{"GA4_CLI_PROFILE", "GA4_CLI_CREDENTIALS_FILE", "GA4_CLI_PROPERTY", "GA4_CLI_REFRESH_TOKEN", "GA4_CLI_BUILTIN_CLIENT", "GA4_CLI_OUTPUT", "GA4_CLI_AGENT_MODE", config.ConfigDataEnv, "GOOGLE_APPLICATION_CREDENTIALS"} {
		t.Setenv(k, "")
	}
	e.cloud = cloudtest.New(t)
	e.cloud.Enabled = []string{"analytics"}
	e.cloud.Scopes = func(map[string]string) []string {
		return []string{"https://www.googleapis.com/auth/analytics.readonly"}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/token") {
			t.Error("asked Google for a token directly")
		}
		e.bearers = append(e.bearers, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		e.paths = append(e.paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(srv.Close)
	e.api, _ = url.Parse(srv.URL)
	orig := auth.OpenBrowser
	t.Cleanup(func() { auth.OpenBrowser = orig })
	auth.OpenBrowser = func(u string) error {
		go func() {
			if res, err := http.Get(u); err == nil {
				res.Body.Close()
			}
		}()
		return nil
	}
	return e
}

func (e *env) run(args ...string) (string, string, error) {
	ctx := context.WithValue(e.t.Context(), oauth2.HTTPClient, &http.Client{Transport: toFake{e.api}})
	var out, errb bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs(append(args, "--json"))
	err := cmd.ExecuteContext(ctx)
	// Only the auth commands may print a token, and only the ones asked to.
	if args[0] != "auth" || args[1] != "export" {
		for _, secret := range e.cloud.Secrets() {
			if strings.Contains(out.String()+errb.String(), secret) {
				e.t.Errorf("%v leaks %s", args, secret)
			}
		}
	}
	return out.String(), errb.String(), err
}

func (e *env) json(args ...string) map[string]any {
	e.t.Helper()
	out, _, err := e.run(args...)
	if err != nil {
		e.t.Fatalf("%v: %v", args, err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		e.t.Fatalf("%v: %s", args, out)
	}
	return m
}

func (e *env) expire(name string) {
	e.t.Helper()
	f := oauthlogin.File{Path: filepath.Join(e.home, ".ga4-cli", name)}
	s, err := f.Load()
	if err != nil {
		e.t.Fatal(err)
	}
	s.ExpiresAt = time.Now().Add(-time.Hour)
	if err := f.Save(*s); err != nil {
		e.t.Fatal(err)
	}
}

func TestLoginRefreshCallExportAndConfigData(t *testing.T) {
	e := newEnv(t)
	if got := e.json("auth", "status"); got["authMethod"] != "adc" || got["loggedIn"] != false {
		t.Fatalf("status = %v", got)
	}
	if got := e.json("auth", "login"); got["authMethod"] != "login" || got["tokenSource"] != "file" || got["missingScopes"] != nil {
		t.Fatalf("login = %v", got)
	}
	if _, _, err := e.run("account", "summaries"); err != nil {
		t.Fatal(err)
	}
	e.expire("token.json")
	for range 2 {
		if _, _, err := e.run("account", "summaries"); err != nil {
			t.Fatal(err)
		}
	}
	if got := e.cloud.Requests("refresh"); len(got) != 1 {
		t.Fatalf("refresh = %v", got)
	}
	if want := []string{"cloud-at-1-alice", "cloud-at-2-alice", "cloud-at-2-alice"}; strings.Join(e.bearers, " ") != strings.Join(want, " ") {
		t.Fatalf("bearers = %v", e.bearers)
	}

	// An outage is retryable and a revoked grant asks for a new login; neither touches the file.
	e.expire("token.json")
	path := filepath.Join(e.home, ".ga4-cli", "token.json")
	before, _ := os.ReadFile(path)
	for _, tc := range []struct {
		status, exit int
		code         string
	}{{503, 6, "google_unavailable"}, {400, 2, "invalid_grant"}} {
		e.cloud.FailStatus, e.cloud.FailCode = tc.status, tc.code
		_, _, err := e.run("account", "summaries")
		if err == nil || cliutil.ExitCode(err) != tc.exit {
			t.Errorf("%s: %v", tc.code, err)
		}
	}
	e.cloud.FailStatus = 0
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Errorf("token file changed: %s", after)
	}

	exp := e.json("auth", "export")
	if exp["refresh_token"] != "cloud-rt-1-alice" || exp["builtin_client"] != true || len(exp["fingerprint"].(string)) != 12 {
		t.Fatalf("export = %v", exp)
	}

	// Only the exported value, in an empty home.
	empty := t.TempDir()
	t.Setenv("HOME", empty)
	t.Setenv(config.ConfigDataEnv, "profiles:\n  me:\n    refresh_token: cloud-rt-1-alice\n    builtin_client: true\n")
	if _, _, err := e.run("account", "summaries", "--profile", "me"); err != nil {
		t.Fatal(err)
	}
	if last := e.bearers[len(e.bearers)-1]; cloudtest.Account(last) != "alice" {
		t.Errorf("bearer = %q", last)
	}
	if _, _, err := e.run("auth", "login"); err == nil || !strings.Contains(err.Error(), "--print-refresh-token") {
		t.Errorf("read-only login = %v", err)
	}
	if entries, _ := os.ReadDir(empty); len(entries) != 0 {
		t.Errorf("files written: %v", entries)
	}
}

func TestProfilesUseTheirOwnAccountAndLogout(t *testing.T) {
	e := newEnv(t)
	for _, account := range []string{"bob", "carol"} {
		e.cloud.Account = account
		e.json("auth", "login", "--profile", account)
	}
	for _, account := range []string{"bob", "carol"} {
		if _, _, err := e.run("account", "summaries", "--profile", account); err != nil {
			t.Fatal(err)
		}
		if last := e.bearers[len(e.bearers)-1]; cloudtest.Account(last) != account {
			t.Errorf("%s: %q", account, last)
		}
	}
	if got := e.json("auth", "logout", "--profile", "bob"); got["removed"] != true {
		t.Errorf("logout = %v", got)
	}
	// Without its token file the name is unknown again.
	if _, _, err := e.run("account", "summaries", "--profile", "bob"); err == nil || cliutil.ExitCode(err) != 3 {
		t.Errorf("after logout: %v", err)
	}
	if _, _, err := e.run("auth", "login", "--profile", "../x"); err == nil || cliutil.ExitCode(err) != 3 {
		t.Errorf("path in a profile name: %v", err)
	}
}

func TestForeignTokenAndReadiness(t *testing.T) {
	e := newEnv(t)
	t.Setenv("GA4_CLI_REFRESH_TOKEN", "someone-elses")
	if _, _, err := e.run("account", "summaries"); err == nil || cliutil.ExitCode(err) != 2 {
		t.Errorf("foreign token: %v", err)
	}
	if got := e.cloud.Requests(""); len(got) != 0 {
		t.Errorf("sent to the cloud: %v", got)
	}
	if got := e.json("auth", "builtin"); got["builtinClientReady"] != true {
		t.Errorf("builtin = %v", got)
	}
	e.cloud.Enabled = []string{"gmail"}
	if got := e.json("auth", "builtin"); got["builtinClientReady"] != false || got["notReadyReason"] != "preparing" {
		t.Errorf("builtin = %v", got)
	}
}
