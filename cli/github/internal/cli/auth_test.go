// @author Seok Kyun. Choi.
// @since 2026-12-22

package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// ghFake is GitHub's OAuth endpoints and API in one server.
type ghFake struct {
	mu        sync.Mutex
	url       string
	clientIDs []string // client_id of every OAuth request
	refreshes int
	auths     []string // Authorization header of every API request
}

func newGHFake(t *testing.T) *ghFake {
	t.Helper()
	f := &ghFake{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if strings.HasPrefix(r.URL.Path, "/login/") {
			_ = r.ParseForm()
			f.clientIDs = append(f.clientIDs, r.PostForm.Get("client_id"))
			if r.PostForm.Has("client_secret") {
				t.Error("client_secret sent")
			}
		}
		switch {
		case r.URL.Path == "/login/device/code":
			_, _ = io.WriteString(w, `{"device_code":"DEVICE-SECRET","user_code":"AB-12","verification_uri":"https://github.test/device","interval":1,"expires_in":900}`)
		case r.URL.Path == "/login/oauth/access_token" && r.PostForm.Get("grant_type") == "refresh_token":
			f.refreshes++
			_, _ = io.WriteString(w, `{"access_token":"ACCESS-2","refresh_token":"REFRESH-2","expires_in":28800}`)
		case r.URL.Path == "/login/oauth/access_token":
			_, _ = io.WriteString(w, `{"access_token":"ACCESS-1","refresh_token":"REFRESH-1","expires_in":28800}`)
		default:
			f.auths = append(f.auths, r.Header.Get("Authorization"))
			_, _ = io.WriteString(w, `{}`)
		}
	}))
	t.Cleanup(srv.Close)
	f.url = srv.URL
	return f
}

// home gives the test an empty HOME and no GITHUB_CLI_* settings.
func home(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	for _, e := range []string{"GITHUB_CLI_PROFILE", "GITHUB_CLI_TOKEN", "GITHUB_CLI_CLIENT_ID", "GITHUB_CLI_CONFIG_DATA", "GITHUB_CLI_AGENT_MODE"} {
		t.Setenv(e, "")
	}
	return dir
}

func setConfig(t *testing.T, dir, content string) {
	t.Helper()
	p := filepath.Join(dir, ".github-cli", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// gh runs the CLI in agent mode and returns stdout, stderr and the error.
func gh(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	cmd := newRootCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(append([]string{"--agent", "--repo", "o/r"}, args...))
	err := cmd.Execute()
	if err != nil {
		cliutil.PrintAgentError(&errOut, err)
	}
	return out.String(), errOut.String(), err
}

func data(t *testing.T, out string) map[string]any {
	t.Helper()
	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("%v: %q", err, out)
	}
	return env.Data
}

func noSecrets(t *testing.T, texts ...string) {
	t.Helper()
	for _, s := range texts {
		for _, secret := range []string{"ACCESS-", "REFRESH-", "DEVICE-SECRET"} {
			if strings.Contains(s, secret) {
				t.Errorf("secret %q in output: %s", secret, s)
			}
		}
	}
}

func setBuiltin(t *testing.T, f *ghFake, id string) {
	t.Helper()
	oldID, oldURL := config.BuiltinClientID, config.GitHubWebURL
	config.BuiltinClientID, config.GitHubWebURL = id, f.url
	t.Cleanup(func() { config.BuiltinClientID, config.GitHubWebURL = oldID, oldURL })
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	var got []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			got = append(got, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAuthWithoutBuiltinClient(t *testing.T) {
	home(t)
	setBuiltin(t, newGHFake(t), "")

	out, _, err := gh(t, "auth", "status")
	if err != nil {
		t.Fatal(err)
	}
	d := data(t, out)
	if d["builtinClientReady"] != false || d["clientSource"] != "" || d["tokenSource"] != "none" {
		t.Errorf("status = %v", d)
	}
	for _, args := range [][]string{{"auth", "login"}, {"auth", "login", "--builtin-client"}} {
		if _, _, err := gh(t, args...); cliutil.ExitCode(err) != 5 {
			t.Errorf("%v: err = %v", args, err)
		}
	}
	if _, _, err := gh(t, "repo", "view", "o/r"); err == nil || !strings.Contains(err.Error(), "GitHub 토큰이 비어있습니다") {
		t.Errorf("err = %v", err)
	}
}

func TestAuthLoginClientChoice(t *testing.T) {
	dir := home(t)
	f := newGHFake(t)
	setBuiltin(t, f, "builtin-id")

	out, errOut, err := gh(t, "auth", "login", "--no-browser")
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	noSecrets(t, out, errOut)
	if first, _, _ := strings.Cut(errOut, "\n"); !strings.Contains(first, "https://github.test/device") || !strings.Contains(first, "AB-12") {
		t.Errorf("first stderr line = %q", first)
	}
	if d := data(t, out); d["clientSource"] != "builtin" || d["tokenSource"] != "file" || d["builtinClientReady"] != true {
		t.Errorf("status = %v", d)
	}

	// 사용자 client_id가 있으면 그것이, --builtin-client면 내장이 쓰인다.
	setConfig(t, dir, "default:\n  client_id: mine\n")
	out, errOut, err = gh(t, "auth", "login", "--no-browser")
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	if d := data(t, out); d["clientSource"] != "file:"+filepath.Join(dir, ".github-cli", "tokens", "default.json") {
		t.Errorf("status = %v", d)
	}
	if _, errOut, err = gh(t, "auth", "login", "--no-browser", "--builtin-client"); err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	want := "builtin-id,builtin-id,mine,mine,builtin-id,builtin-id"
	if got := strings.Join(f.clientIDs, ","); got != want {
		t.Errorf("client ids = %s, want %s", got, want)
	}
}

func TestAuthLoginExportThenConfigData(t *testing.T) {
	dir := home(t)
	f := newGHFake(t)
	setConfig(t, dir, "profiles:\n  work:\n    host: \""+f.url+"\"\n    client_id: mine\n")

	out, errOut, err := gh(t, "--profile", "work", "auth", "login", "--no-browser")
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	noSecrets(t, out, errOut)
	out, errOut, err = gh(t, "--profile", "work", "auth", "export")
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	d := data(t, out)
	if d["access_token"] != "ACCESS-1" || d["refresh_token"] != "REFRESH-1" || d["expires_at"] == "" || d["builtin_client"] != false || d["fingerprint"] == "" {
		t.Errorf("export = %v", d)
	}

	empty := home(t)
	// 따옴표 없는 시각도 읽는다.
	t.Setenv("GITHUB_CLI_CONFIG_DATA", "default:\n  host: \""+f.url+"\"\n  client_id: mine\n  oauth_token: "+d["access_token"].(string)+
		"\n  oauth_refresh_token: "+d["refresh_token"].(string)+"\n  oauth_expires_at: "+d["expires_at"].(string)+"\n")
	if _, errOut, err = gh(t, "repo", "view", "o/r"); err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	if got := f.auths[len(f.auths)-1]; got != "Bearer ACCESS-1" {
		t.Errorf("Authorization = %q", got)
	}
	out, errOut, err = gh(t, "auth", "refresh")
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	if d := data(t, out); d["access_token"] != "ACCESS-2" || d["refresh_token"] != "REFRESH-2" {
		t.Errorf("refresh = %v", d)
	}
	if _, _, err := gh(t, "auth", "login", "--no-browser"); cliutil.ExitCode(err) != 5 {
		t.Errorf("login with config data: %v", err)
	}
	out, errOut, err = gh(t, "auth", "login", "--no-browser", "--print-refresh-token")
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	noSecrets(t, errOut)
	if data(t, out)["refresh_token"] != "REFRESH-1" {
		t.Errorf("login = %s", out)
	}
	if got := files(t, empty); len(got) != 0 {
		t.Errorf("files written: %v", got)
	}
}

func TestAuthExpiredConfigTokenIsNotRefreshed(t *testing.T) {
	dir := home(t)
	f := newGHFake(t)
	setConfig(t, dir, "default:\n  host: \""+f.url+"\"\n  client_id: mine\n  oauth_token: ACCESS-OLD\n  oauth_refresh_token: REFRESH-OLD\n  oauth_expires_at: \"2020-01-01T00:00:00Z\"\n")

	_, errOut, err := gh(t, "repo", "view", "o/r")
	if cliutil.ExitCode(err) != 2 {
		t.Errorf("err = %v", err)
	}
	noSecrets(t, errOut)
	if f.refreshes != 0 || len(f.auths) != 0 {
		t.Errorf("refreshes = %d, api calls = %d", f.refreshes, len(f.auths))
	}
}

func TestAuthTokenOrderAndLoginFileRefresh(t *testing.T) {
	dir := home(t)
	f := newGHFake(t)
	base := "default:\n  host: \"" + f.url + "\"\n  client_id: mine\n"
	setConfig(t, dir, base)
	if _, errOut, err := gh(t, "auth", "login", "--no-browser"); err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	file, err := config.TokenFile("default")
	if err != nil {
		t.Fatal(err)
	}
	s, err := file.Load()
	if err != nil {
		t.Fatal(err)
	}
	s.ExpiresAt = time.Now().Add(-time.Hour)
	if err := file.Save(*s); err != nil {
		t.Fatal(err)
	}

	// token·oauth_token이 로그인 파일보다 먼저다 — 헤더는 지금 방식 그대로다.
	for _, key := range []string{"token", "oauth_token"} {
		setConfig(t, dir, base+"  "+key+": PAT\n")
		if _, errOut, err := gh(t, "repo", "view", "o/r"); err != nil {
			t.Fatalf("%v\n%s", err, errOut)
		}
		if got := f.auths[len(f.auths)-1]; got != "Bearer PAT" || f.refreshes != 0 {
			t.Errorf("%s: Authorization = %q, refreshes = %d", key, got, f.refreshes)
		}
	}
	_, errOut, err := gh(t, "auth", "login", "--no-browser")
	if err != nil || !strings.Contains(errOut, "먼저 쓰입니다") {
		t.Errorf("err = %v, stderr = %s", err, errOut)
	}
	if err := file.Save(*s); err != nil {
		t.Fatal(err)
	}

	setConfig(t, dir, base)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			if _, errOut, err := gh(t, "repo", "view", "o/r"); err != nil {
				t.Errorf("%v\n%s", err, errOut)
			}
		})
	}
	wg.Wait()
	if f.refreshes != 1 || f.auths[len(f.auths)-1] != "Bearer ACCESS-2" {
		t.Errorf("refreshes = %d, auths = %v", f.refreshes, f.auths)
	}

	// 프로필 host가 바뀌면 로그인 토큰을 보내지 않는다.
	other := newGHFake(t)
	setConfig(t, dir, "default:\n  host: \""+other.url+"\"\n")
	if _, _, err := gh(t, "repo", "view", "o/r"); err == nil || len(other.auths) != 0 {
		t.Errorf("err = %v, auths = %v", err, other.auths)
	}
}

func TestAuthLoginOnlyProfile(t *testing.T) {
	home(t)
	f := newGHFake(t)
	setBuiltin(t, f, "builtin-id")

	if _, _, err := gh(t, "--profile", "new", "repo", "view", "o/r"); cliutil.ExitCode(err) != 5 {
		t.Errorf("unknown profile: %v", err)
	}
	if _, errOut, err := gh(t, "--profile", "new", "auth", "login", "--no-browser"); err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	out, _, err := gh(t, "config", "profile", "list")
	if err != nil || !strings.Contains(out, `"new"`) {
		t.Errorf("list = %s, %v", out, err)
	}

	cred := newRootCmd()
	var buf bytes.Buffer
	cred.SetOut(&buf)
	cred.SetIn(strings.NewReader("protocol=https\nhost=github.com\n\n"))
	cred.SetArgs([]string{"credential", "get"})
	if err := cred.Execute(); err != nil || buf.String() != "username=x-access-token\npassword=ACCESS-1\n" {
		t.Errorf("credential = %q, %v", buf.String(), err)
	}

	out, _, err = gh(t, "--profile", "new", "auth", "logout")
	if err != nil || data(t, out)["removed"] != true {
		t.Errorf("logout = %s, %v", out, err)
	}
	if _, _, err := gh(t, "--profile", "new", "auth", "export"); err == nil {
		t.Error("export after logout: want error")
	}
}
