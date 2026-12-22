// @author Seok Kyun. Choi.
// @since 2026-12-22

package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/config"
)

const threeProfiles = `default:
  client_id: default-id
  tenant: corp
  scopes: [Mail.Read]
auth:
  refresh_token: rt-default
profiles:
  own:
    client_id: own-id
    refresh_token: rt-own
  app:
    builtin_client: true
    refresh_token: rt-app
  shared:
    refresh_token: rt-shared
  bare:
`

type redirect struct {
	to   *url.URL
	next http.RoundTripper
}

func (r redirect) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.HasPrefix(req.URL.Host, "127.0.0.1") || strings.HasPrefix(req.URL.Host, "localhost") {
		return r.next.RoundTrip(req)
	}
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host, req.Host = r.to.Scheme, r.to.Host, ""
	return r.next.RoundTrip(req)
}

type tokenCall struct {
	path string
	form url.Values
}

// cloud sends every request for Microsoft's hosts to a fake that rotates the
// refresh token, so the commands run with their real client.
func cloud(t *testing.T) func() []tokenCall {
	t.Helper()
	var mu sync.Mutex
	var calls []tokenCall
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !strings.HasSuffix(r.URL.Path, "/token") {
			_, _ = io.WriteString(w, `{"value":[]}`)
			return
		}
		_ = r.ParseForm()
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, tokenCall{r.URL.Path, r.PostForm})
		_, _ = io.WriteString(w, `{"access_token":"A","refresh_token":"rt-rotated","expires_in":3600}`)
	}))
	t.Cleanup(srv.Close)
	to, _ := url.Parse(srv.URL)
	orig := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = orig })
	http.DefaultTransport = redirect{to, orig}
	return func() []tokenCall {
		mu.Lock()
		defer mu.Unlock()
		return append([]tokenCall(nil), calls...)
	}
}

func setConfig(t *testing.T, dir, yaml string, fromEnv bool) {
	t.Helper()
	if fromEnv {
		t.Setenv(config.ConfigDataEnv, yaml)
		return
	}
	t.Setenv(config.ConfigDataEnv, "")
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestEachProfileUsesItsOwnClientAndToken(t *testing.T) {
	for _, fromEnv := range []bool{false, true} {
		dir := isolate(t)
		builtinID(t, "builtin-id")
		calls := cloud(t)
		setConfig(t, dir, threeProfiles, fromEnv)

		for _, tc := range []struct{ profile, client, token, tenant, file string }{
			{"default", "default-id", "rt-default", "corp", "token.json"},
			{"own", "own-id", "rt-own", "common", "token-own.json"},
			{"app", "builtin-id", "rt-app", "common", "token-app.json"},
			{"shared", "default-id", "rt-shared", "corp", "token-shared.json"},
		} {
			before, _ := os.ReadDir(dir)
			out, errOut, err := run(t, "--agent", "mail", "folders", "--profile", tc.profile)
			if err != nil {
				t.Fatalf("env=%t %s: %v", fromEnv, tc.profile, err)
			}
			c := calls()
			got := c[len(c)-1]
			if got.form.Get("client_id") != tc.client || got.form.Get("refresh_token") != tc.token || !strings.HasPrefix(got.path, "/"+tc.tenant+"/") {
				t.Errorf("env=%t %s: %s %v", fromEnv, tc.profile, got.path, got.form)
			}
			if strings.Contains(out+errOut, "rt-") {
				t.Errorf("token in output: %s %s", out, errOut)
			}
			// Only this profile's token file appears.
			if after, _ := os.ReadDir(dir); len(after) != len(before)+1 {
				t.Errorf("%s: files %v", tc.profile, after)
			}
			if _, err := os.Stat(filepath.Join(dir, tc.file)); err != nil {
				t.Errorf("%s: %v", tc.profile, err)
			}
		}
		// Each file is compared with its own profile's config token.
		for _, p := range []string{"default", "own", "app"} {
			if d := statusOf(t, "--profile", p); d["refreshTokenRotated"] != true || d["tokenSource"] != "file" {
				t.Errorf("%s: %v", p, d)
			}
		}
	}
}

func TestUnknownProfileSendsNothing(t *testing.T) {
	dir := isolate(t)
	builtinID(t, "builtin-id")
	calls := cloud(t)
	setConfig(t, dir, threeProfiles, false)

	for _, args := range [][]string{{"mail", "folders"}, {"auth", "export"}} {
		_, _, err := run(t, append(args, "--profile", "nope")...)
		if err == nil || cliutil.ExitCode(err) != 3 {
			t.Fatalf("%v: %v", args, err)
		}
		msg := err.Error()
		if !strings.Contains(msg, "nope") || !strings.Contains(msg, "app, bare, default, own, shared") || strings.Contains(msg, "rt-") {
			t.Errorf("%v: %s", args, msg)
		}
	}
	if d := statusOf(t, "--profile", "nope"); d["tokenSource"] != "none" {
		t.Errorf("status: %v", d)
	}
	if _, _, err := run(t, "mail", "folders", "--profile", "bare"); err == nil || cliutil.ExitCode(err) != 2 {
		t.Errorf("bare: %v", err)
	}
	if c := calls(); len(c) != 0 {
		t.Errorf("requests: %v", c)
	}
}

// browser follows the login address printed on stderr.
type browser struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	done bool
}

var authURL = regexp.MustCompile(`https://\S+/authorize\?\S+`)

func (b *browser) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Write(p)
	if raw := authURL.FindString(b.buf.String()); raw != "" && !b.done {
		b.done = true
		u, err := url.Parse(raw)
		if err != nil {
			return 0, err
		}
		q := u.Query()
		go func() {
			resp, err := http.Get(q.Get("redirect_uri") + "/?code=THECODE&state=" + q.Get("state"))
			if err == nil {
				resp.Body.Close()
			}
		}()
	}
	return len(p), nil
}

func TestLoginOfNewProfileLeavesOthersAlone(t *testing.T) {
	dir := isolate(t)
	builtinID(t, "builtin-id")
	calls := cloud(t)
	setConfig(t, dir, threeProfiles, false)
	other := filepath.Join(dir, "token.json")
	if err := os.WriteFile(other, []byte(`{"refresh_token":"rt-file"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := NewRootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(&browser{})
	cmd.SetArgs([]string{"auth", "login", "--profile", "fresh", "--no-browser", "--timeout", "10s"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := run(t, "mail", "folders", "--profile", "fresh"); err != nil {
		t.Fatal(err)
	}
	if c := calls(); c[0].form.Get("client_id") != "default-id" {
		t.Errorf("login: %v", c[0].form)
	}
	if b, _ := os.ReadFile(other); string(b) != `{"refresh_token":"rt-file"}` {
		t.Errorf("other token file changed: %s", b)
	}
}

func TestDefaultProfileNameKeepsDefaultToken(t *testing.T) {
	const yaml = `default:
  profile: work
  client_id: default-id
auth:
  refresh_token: rt-default
profiles:
  other:
    refresh_token: rt-other
`
	for _, fromEnv := range []bool{false, true} {
		dir := isolate(t)
		builtinID(t, "")
		calls := cloud(t)
		setConfig(t, dir, yaml, fromEnv)
		if _, _, err := run(t, "mail", "folders"); err != nil {
			t.Fatal(err)
		}
		if c := calls(); c[0].form.Get("refresh_token") != "rt-default" {
			t.Errorf("form: %v", c[0].form)
		}
		if _, _, err := run(t, "mail", "folders", "--profile", "typo"); err == nil || cliutil.ExitCode(err) != 3 || len(calls()) != 1 {
			t.Errorf("typo: %v", err)
		}
	}
}

func TestBuiltinReadsNoConfig(t *testing.T) {
	dir := isolate(t)
	builtinID(t, "builtin-id")
	setConfig(t, dir, "default: [broken", false)
	out, _, err := run(t, "--agent", "auth", "builtin")
	if _, d := envelope(t, out); err != nil || d["builtinClientReady"] != true {
		t.Errorf("builtin = %s, %v", out, err)
	}
}
