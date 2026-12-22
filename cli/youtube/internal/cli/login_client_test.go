// @author Seok Kyun. Choi.
// @since 2026-12-22
package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/oauth2"

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/login"
)

// google is a fake of the Google token endpoint and APIs. Requests to any
// host reach it through the context HTTP client.
type google struct {
	srv *httptest.Server
	mu  sync.Mutex
	// token holds the forms posted to the token endpoint.
	token     []url.Values
	challenge string
	fail      string
}

type rewrite struct{ to *url.URL }

func (r rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host, req.Host = r.to.Scheme, r.to.Host, ""
	return http.DefaultTransport.RoundTrip(req)
}

func newGoogle(t *testing.T) *google {
	t.Helper()
	g := &google{}
	g.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/token" {
			_, _ = io.WriteString(w, `{"items":[{"id":"UC1","snippet":{"title":"ch"},"statistics":{},"contentDetails":{"relatedPlaylists":{}}}]}`)
			return
		}
		_ = r.ParseForm()
		g.mu.Lock()
		defer g.mu.Unlock()
		// A client from a JSON file authenticates with the basic header.
		if id, secret, ok := r.BasicAuth(); ok {
			r.PostForm.Set("client_id", id)
			r.PostForm.Set("client_secret", secret)
		}
		g.token = append(g.token, r.PostForm)
		if g.fail != "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, g.fail)
			return
		}
		_, _ = io.WriteString(w, `{"access_token":"secret-at","refresh_token":"secret-rt","token_type":"Bearer","expires_in":3600}`)
	}))
	t.Cleanup(g.srv.Close)

	orig := login.OpenBrowser
	t.Cleanup(func() { login.OpenBrowser = orig })
	login.OpenBrowser = func(consent string) error {
		u, err := url.Parse(consent)
		if err != nil {
			return err
		}
		q := u.Query()
		if q.Get("code_challenge_method") != "S256" {
			return fmt.Errorf("no PKCE: %s", consent)
		}
		g.mu.Lock()
		g.challenge = q.Get("code_challenge")
		g.mu.Unlock()
		go func() {
			resp, err := http.Get(q.Get("redirect_uri") + "/?code=secret-code&state=" + q.Get("state"))
			if err == nil {
				resp.Body.Close()
			}
		}()
		return nil
	}
	return g
}

func (g *google) run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	to, err := url.Parse(g.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(t.Context(), oauth2.HTTPClient, &http.Client{Transport: rewrite{to}})
	var out, errb bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs(append(args, "--json"))
	err = cmd.ExecuteContext(ctx)
	return out.String(), errb.String(), err
}

func (g *google) lastToken(t *testing.T) url.Values {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.token) == 0 {
		t.Fatal("no token request")
	}
	return g.token[len(g.token)-1]
}

func loginEnv(t *testing.T, builtinID string) string {
	t.Helper()
	dir := isolate(t)
	for _, k := range []string{"YOUTUBE_CLI_CLIENT_ID", "YOUTUBE_CLI_CLIENT_SECRET", "YOUTUBE_CLI_REFRESH_TOKEN", "YOUTUBE_CLI_BUILTIN_CLIENT", config.ConfigDataEnv} {
		t.Setenv(k, "")
	}
	orig := config.BuiltinClientID
	t.Cleanup(func() { config.BuiltinClientID = orig })
	config.BuiltinClientID = builtinID
	return dir
}

func writeSecret(t *testing.T, dir string) {
	t.Helper()
	data := `{"installed":{"client_id":"user-id","client_secret":"user-secret","auth_uri":"https://a.example/auth","token_uri":"https://a.example/token","redirect_uris":["http://localhost"]}}`
	if err := os.WriteFile(filepath.Join(dir, "client_secret.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("decode %q: %v", s, err)
	}
	return m
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out = append(out, filepath.Base(p))
		}
		return nil
	})
	return out
}

func noSecrets(t *testing.T, texts ...string) {
	t.Helper()
	for _, s := range texts {
		for _, bad := range []string{"secret-at", "secret-rt", "secret-code", "user-secret"} {
			if strings.Contains(s, bad) {
				t.Errorf("output leaks %s: %s", bad, s)
			}
		}
	}
}

func TestNoBuiltinClientKeepsErrors(t *testing.T) {
	loginEnv(t, "")
	g := newGoogle(t)

	out, _, err := g.run(t, "auth", "status")
	if err != nil {
		t.Fatal(err)
	}
	st := decode(t, out)
	if st["builtinClientReady"] != false || st["clientSource"] != "" || st["tokenSource"] != "none" {
		t.Errorf("status = %v", st)
	}
	out, _, err = g.run(t, "auth", "builtin")
	if err != nil || decode(t, out)["builtinClientReady"] != false {
		t.Errorf("builtin = %s, %v", out, err)
	}
	if _, _, err = g.run(t, "auth", "login"); err == nil || !strings.Contains(err.Error(), "클라이언트 파일이 없습니다") {
		t.Errorf("login err = %v", err)
	}
	if _, _, err = g.run(t, "auth", "login", "--builtin-client"); err == nil || !strings.Contains(err.Error(), "내장 OAuth 클라이언트가 없습니다") {
		t.Errorf("builtin login err = %v", err)
	}
	if _, _, err = g.run(t, "auth", "export"); err == nil {
		t.Error("export without a token must fail")
	}
}

func TestClientChoiceAndPKCE(t *testing.T) {
	dir := loginEnv(t, "builtin-id")
	g := newGoogle(t)

	for _, tc := range []struct {
		name, client, source string
		userFile             bool
		args                 []string
	}{
		{"builtin only", "builtin-id", "builtin", false, nil},
		{"user wins", "user-id", "file:", true, nil},
		{"forced builtin", "builtin-id", "builtin", true, []string{"--builtin-client"}},
	} {
		if tc.userFile {
			writeSecret(t, dir)
		}
		out, errOut, err := g.run(t, append([]string{"auth", "login"}, tc.args...)...)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		noSecrets(t, out, errOut)
		form := g.lastToken(t)
		sum := sha256.Sum256([]byte(form.Get("code_verifier")))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
			t.Errorf("%s: verifier does not match challenge", tc.name)
		}
		if got := form.Get("client_id"); got != tc.client {
			t.Errorf("%s: client_id = %q", tc.name, got)
		}
		if tc.client == "builtin-id" && form.Has("client_secret") {
			t.Errorf("%s: builtin client sent a secret", tc.name)
		}
		if src, _ := decode(t, out)["clientSource"].(string); !strings.HasPrefix(src, tc.source) {
			t.Errorf("%s: clientSource = %q", tc.name, src)
		}
		// The token stays with the client that issued it.
		st, _, err := g.run(t, "auth", "status")
		if err != nil {
			t.Fatal(err)
		}
		if src, _ := decode(t, st)["clientSource"].(string); !strings.HasPrefix(src, tc.source) {
			t.Errorf("%s: status clientSource = %q", tc.name, src)
		}
	}
}

func TestExportedTokenRunsFromConfigDataWithoutFiles(t *testing.T) {
	loginEnv(t, "builtin-id")
	g := newGoogle(t)
	if _, _, err := g.run(t, "auth", "login"); err != nil {
		t.Fatal(err)
	}
	out, _, err := g.run(t, "auth", "export")
	if err != nil {
		t.Fatal(err)
	}
	exp := decode(t, out)
	if exp["refresh_token"] != "secret-rt" || exp["builtin_client"] != true || len(exp["fingerprint"].(string)) != 12 {
		t.Fatalf("export = %v", exp)
	}

	home := loginEnv(t, "builtin-id")
	t.Setenv(config.ConfigDataEnv, "default:\n  refresh_token: secret-rt\n  builtin_client: true\n")
	out, errOut, err := g.run(t, "channel", "view")
	if err != nil {
		t.Fatal(err)
	}
	noSecrets(t, out, errOut)
	form := g.lastToken(t)
	if form.Get("grant_type") != "refresh_token" || form.Get("client_id") != "builtin-id" || form.Has("client_secret") {
		t.Errorf("refresh form = %v", form)
	}
	out, errOut, err = g.run(t, "auth", "status")
	if err != nil || decode(t, out)["tokenSource"] != "config" {
		t.Errorf("status = %s, %v", out, err)
	}
	noSecrets(t, out, errOut)

	if _, _, err := g.run(t, "auth", "login"); err == nil || !strings.Contains(err.Error(), "--print-refresh-token") {
		t.Errorf("read-only login err = %v", err)
	}
	out, errOut, err = g.run(t, "auth", "login", "--print-refresh-token")
	if err != nil || decode(t, out)["refreshToken"] != "secret-rt" {
		t.Errorf("print login = %s, %v", out, err)
	}
	noSecrets(t, errOut)
	if got := files(t, home); len(got) != 0 {
		t.Errorf("files written: %v", got)
	}
}

func TestConfigDataDoesNotRewriteTokenFile(t *testing.T) {
	dir := loginEnv(t, "")
	writeSecret(t, dir)
	g := newGoogle(t)
	before := []byte(`{"refresh_token":"secret-rt"}`)
	path := filepath.Join(dir, "token.json")
	if err := os.WriteFile(path, before, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(config.ConfigDataEnv, "output:\n  color: false\n")
	if _, _, err := g.run(t, "channel", "view"); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(after, before) {
		t.Errorf("token file rewritten: %s", after)
	}
}

func TestProfilesSection(t *testing.T) {
	loginEnv(t, "")
	g := newGoogle(t)
	t.Setenv(config.ConfigDataEnv, `default:
  client_id: id-default
  refresh_token: rt-default
profiles:
  work:
    client_id: id-work
    client_secret: s-work
    refresh_token: rt-work
  shared:
    refresh_token: rt-shared
`)
	for profile, want := range map[string][2]string{
		"default": {"id-default", "rt-default"},
		"work":    {"id-work", "rt-work"},
		"shared":  {"id-default", "rt-shared"},
	} {
		if _, _, err := g.run(t, "channel", "view", "--profile", profile); err != nil {
			t.Fatalf("%s: %v", profile, err)
		}
		form := g.lastToken(t)
		if got := [2]string{form.Get("client_id"), form.Get("refresh_token")}; got != want {
			t.Errorf("%s: %v", profile, got)
		}
	}
	// A profile without its own token never borrows the default one.
	if _, _, err := g.run(t, "auth", "export", "--profile", "other"); err == nil {
		t.Error("profile other must have no token")
	}
}

func TestTokenEndpointErrorHidesBody(t *testing.T) {
	loginEnv(t, "builtin-id")
	g := newGoogle(t)
	g.fail = `{"trace":"secret-rt"}`
	t.Setenv("YOUTUBE_CLI_REFRESH_TOKEN", "secret-rt")
	for _, args := range [][]string{{"channel", "view"}, {"auth", "login"}} {
		out, errOut, err := g.run(t, args...)
		if err == nil {
			t.Fatalf("%v: no error", args)
		}
		noSecrets(t, out, errOut, err.Error())
	}
}
