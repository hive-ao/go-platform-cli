// @author Seok Kyun. Choi.
// @since 2026-10-09
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin/cloudtest"
)

// run executes the CLI in-process with an isolated state dir and returns
// stdout, stderr and the error.
func run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var out, errb bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), errb.String(), err
}

func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("YOUTUBE_CLI_HOME", dir)
	for _, k := range []string{"YOUTUBE_CLI_PROFILE", "YOUTUBE_CLI_CLIENT_SECRET_FILE", "YOUTUBE_CLI_AGENT_MODE", "YOUTUBE_CLI_OUTPUT"} {
		t.Setenv(k, "")
	}
	// No test may reach the real hive cloud.
	old := oauthlogin.CloudURL
	t.Cleanup(func() { oauthlogin.CloudURL = old })
	oauthlogin.CloudURL = cloudtest.DeadURL()
	return dir
}

// fake points every command at an httptest server instead of YouTube.
func fake(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	orig := cliutil.NewClient
	t.Cleanup(func() { cliutil.NewClient = orig })
	cliutil.NewClient = func(ctx context.Context, _ *config.Config) (*youtube.Client, error) {
		return youtube.NewClient(ctx, youtube.Options{HTTPClient: srv.Client(), Endpoint: srv.URL, AnalyticsEndpoint: srv.URL})
	}
}

func neverConnect(t *testing.T) {
	t.Helper()
	orig := cliutil.NewClient
	t.Cleanup(func() { cliutil.NewClient = orig })
	cliutil.NewClient = func(context.Context, *config.Config) (*youtube.Client, error) {
		t.Error("API client must not be built when the arguments are invalid")
		return nil, errors.New("unreachable")
	}
}

func find(root *cobra.Command, path ...string) *cobra.Command {
	cmd := root
	for _, name := range path {
		var next *cobra.Command
		for _, c := range cmd.Commands() {
			if c.Name() == name {
				next = c
			}
		}
		if next == nil {
			return nil
		}
		cmd = next
	}
	return cmd
}

func TestCommandTreeHasEveryFeatureAndNoDelete(t *testing.T) {
	root := NewRootCmd()
	want := [][]string{
		{"config", "init"}, {"auth", "login"}, {"auth", "status"}, {"auth", "logout"},
		{"channel", "view"}, {"video", "list"}, {"video", "view"}, {"video", "upload"}, {"video", "update"}, {"video", "thumbnail"},
		{"search"}, {"playlist", "list"}, {"playlist", "view"}, {"playlist", "create"}, {"playlist", "update"}, {"playlist", "add"},
		{"comment", "list"}, {"comment", "reply"}, {"caption", "list"}, {"caption", "upload"}, {"analytics", "report"},
	}
	for _, p := range want {
		if find(root, p...) == nil {
			t.Errorf("missing command %v", p)
		}
	}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			for _, banned := range []string{"delete", "remove", "rm"} {
				if sub.Name() == banned {
					t.Errorf("delete-like command %q under %s", banned, c.CommandPath())
				}
			}
			walk(sub)
		}
	}
	walk(root)
}

func TestAuthErrorsWithoutClientSecretOrToken(t *testing.T) {
	dir := isolate(t)

	// With no client of one's own the way in is the hive cloud: just log in.
	_, _, err := run(t, "channel", "view")
	var ae *cliutil.AuthError
	if !errors.As(err, &ae) || !strings.Contains(err.Error(), "로그인되어 있지 않습니다") || cliutil.ExitCode(err) != 2 {
		t.Fatalf("no client, no token: want not-logged-in AuthError, got %v", err)
	}
	var env bytes.Buffer
	cliutil.PrintAgentError(&env, err)
	if !strings.Contains(env.String(), `"code": "auth"`) || !strings.Contains(env.String(), "auth login") {
		t.Fatalf("agent envelope (login hint): %s", env.String())
	}

	// A token of a user client with the client file gone still names the file.
	t.Setenv("YOUTUBE_CLI_REFRESH_TOKEN", "rt")
	_, _, err = run(t, "channel", "view")
	if !errors.As(err, &ae) || !strings.Contains(err.Error(), "client_secret") {
		t.Fatalf("no client secret: want AuthError naming the file, got %v", err)
	}
	env.Reset()
	cliutil.PrintAgentError(&env, err)
	if !strings.Contains(env.String(), "config init") || strings.Contains(env.String(), "auth login") {
		t.Fatalf("agent envelope (client file guidance, no login hint): %s", env.String())
	}
	t.Setenv("YOUTUBE_CLI_REFRESH_TOKEN", "")

	secret := `{"installed":{"client_id":"cid","client_secret":"s","auth_uri":"https://a/auth","token_uri":"https://a/token","redirect_uris":["http://localhost"]}}`
	if err := os.WriteFile(filepath.Join(dir, "client_secret.json"), []byte(secret), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = run(t, "video", "list")
	if !errors.As(err, &ae) || !strings.Contains(err.Error(), "로그인되어 있지 않습니다") {
		t.Fatalf("no token: want not-logged-in AuthError, got %v", err)
	}
	if !strings.Contains(cliutil.HumanMessage(err), "youtube-cli auth login") {
		t.Fatalf("human message lacks login hint: %s", cliutil.HumanMessage(err))
	}

	_, _, err = run(t, "--profile", "work", "analytics", "report", "--metrics", "views")
	if !errors.As(err, &ae) || !strings.Contains(err.Error(), "work") {
		t.Fatalf("profile should be named in the error: %v", err)
	}
}

func TestAuthStatusAndLogoutNeedNoNetworkOrLogin(t *testing.T) {
	dir := isolate(t)
	out, _, err := run(t, "auth", "status", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Status string
		Data   struct {
			Profile           string
			ClientSecretFound bool
			LoggedIn          bool
		}
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if env.Status != "success" || env.Data.Profile != "default" || env.Data.ClientSecretFound || env.Data.LoggedIn {
		t.Fatalf("status: %+v", env)
	}

	tok := filepath.Join(dir, "token-work.json")
	if err := os.WriteFile(tok, []byte(`{"access_token":"a","refresh_token":"r"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, _ = run(t, "auth", "status", "--agent", "--profile", "work")
	if !strings.Contains(out, `"loggedIn": true`) {
		t.Fatalf("work profile should be logged in: %s", out)
	}
	if _, _, err := run(t, "auth", "logout", "--profile", "work"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tok); !os.IsNotExist(err) {
		t.Fatal("logout must delete the profile's token file")
	}
	if _, _, err := run(t, "auth", "logout", "--profile", "work"); err != nil {
		t.Fatalf("second logout must be a no-op: %v", err)
	}
}

func TestArgumentValidationHappensBeforeAnyAPICall(t *testing.T) {
	isolate(t)
	neverConnect(t)
	video := filepath.Join(t.TempDir(), "v.mp4")
	_ = os.WriteFile(video, []byte("x"), 0o600)

	cases := map[string][]string{
		"upload no title":        {"video", "upload", video},
		"upload bad privacy":     {"video", "upload", video, "--title", "t", "--privacy", "secret"},
		"upload missing file":    {"video", "upload", "/nonexistent.mp4", "--title", "t"},
		"upload schedule+public": {"video", "upload", video, "--title", "t", "--privacy", "public", "--publish-at", "2026-10-20T09:00:00+09:00"},
		"upload bad time":        {"video", "upload", video, "--title", "t", "--publish-at", "tomorrow"},
		"update nothing":         {"video", "update", "vid"},
		"playlist create":        {"playlist", "create"},
		"playlist update":        {"playlist", "update", "pl"},
		"search bad type":        {"search", "x", "--type", "live"},
		"comment reply":          {"comment", "reply", "c1"},
		"caption upload":         {"caption", "upload", "vid", video},
		"analytics no metrics":   {"analytics", "report"},
		"video list conflict":    {"video", "list", "--mine", "--playlist", "pl"},
		"config init bad prof":   {"config", "init", "--profile", "../x"},
	}
	for name, args := range cases {
		_, _, err := run(t, args...)
		var ae *cliutil.ArgError
		if !errors.As(err, &ae) || cliutil.ExitCode(err) != 3 {
			t.Errorf("%s: want ArgError/exit 3, got %v", name, err)
		}
	}
}

func TestUploadDefaultsToPrivateAndKeepsStdoutClean(t *testing.T) {
	isolate(t)
	var meta map[string]any
	fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/upload/youtube/v3/videos" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		_, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		part, _ := multipart.NewReader(r.Body, params["boundary"]).NextPart()
		b, _ := io.ReadAll(part)
		_ = json.Unmarshal(b, &meta)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"newvid","snippet":{"title":"T"},"status":{"privacyStatus":"private"}}`))
	})
	video := filepath.Join(t.TempDir(), "v.mp4")
	_ = os.WriteFile(video, []byte("tiny video"), 0o600)

	out, errOut, err := run(t, "video", "upload", video, "--title", "T", "--tags", "a, b", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	status := meta["status"].(map[string]any)
	if status["privacyStatus"] != "private" {
		t.Fatalf("default privacy must be private, sent %v", status)
	}
	if tags := meta["snippet"].(map[string]any)["tags"].([]any); len(tags) != 2 || tags[1] != "b" {
		t.Fatalf("tags: %v", tags)
	}
	var env struct {
		Status string
		Data   struct{ ID, Privacy string }
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("stdout must be exactly one JSON document: %v\n%s", err, out)
	}
	if env.Data.ID != "newvid" || env.Data.Privacy != "private" {
		t.Fatalf("result: %+v", env)
	}
	_ = errOut // progress, if any, goes to stderr only
}

func TestListAndReportCommandsRenderAllFormats(t *testing.T) {
	isolate(t)
	fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/youtube/v3/channels":
			_, _ = w.Write([]byte(`{"items":[{"id":"UC1","snippet":{"title":"Chan"},"statistics":{"subscriberCount":"5"},"contentDetails":{"relatedPlaylists":{"uploads":"UU1"}}}]}`))
		case "/youtube/v3/playlistItems":
			_, _ = w.Write([]byte(`{"items":[{"contentDetails":{"videoId":"v1"}}]}`))
		case "/youtube/v3/videos":
			_, _ = w.Write([]byte(`{"items":[{"id":"v1","snippet":{"title":"First","description":"d"},"status":{"privacyStatus":"public"},"statistics":{"viewCount":"7"}}]}`))
		case "/v2/reports":
			if r.URL.Query().Get("metrics") != "views" || r.URL.Query().Get("dimensions") != "day" {
				t.Errorf("report query %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"columnHeaders":[{"name":"day","columnType":"DIMENSION"},{"name":"views","columnType":"METRIC"}],"rows":[["2026-10-01",10]]}`))
		default:
			t.Errorf("unexpected %s", r.URL)
		}
	})

	out, _, err := run(t, "video", "list", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	var list struct {
		Data struct{ Videos []struct{ ID string } }
		Meta struct{ Total int }
	}
	if err := json.Unmarshal([]byte(out), &list); err != nil || len(list.Data.Videos) != 1 || list.Data.Videos[0].ID != "v1" || list.Meta.Total != 1 {
		t.Fatalf("agent list: %v %s", err, out)
	}

	out, _, err = run(t, "video", "list")
	if err != nil || !strings.HasPrefix(out, "ID") || !strings.Contains(out, "First") {
		t.Fatalf("human list: %v %q", err, out)
	}

	out, _, err = run(t, "analytics", "report", "--metrics", "views", "--dimensions", "day", "--json")
	var rep struct {
		Columns  []struct{ Name string }
		Rows     [][]any
		RowCount int
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil || rep.RowCount != 1 || rep.Columns[1].Name != "views" {
		t.Fatalf("report json: %v %s", err, out)
	}
	out, _, _ = run(t, "analytics", "report", "--metrics", "views", "--dimensions", "day")
	if !strings.Contains(out, "day") || !strings.Contains(out, "2026-10-01") {
		t.Fatalf("report table: %q", out)
	}

	out, _, err = run(t, "channel", "view", "--yaml")
	if err != nil || !strings.Contains(out, "title: Chan") {
		t.Fatalf("channel yaml: %v %q", err, out)
	}
}

func TestAPIErrorMapsToCodeAndExit(t *testing.T) {
	isolate(t)
	fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"code":403,"message":"quota","errors":[{"reason":"quotaExceeded"}]}}`))
	})
	_, _, err := run(t, "search", "q")
	if cliutil.ExitCode(err) != 5 {
		t.Fatalf("quota should exit 5, got %d (%v)", cliutil.ExitCode(err), err)
	}
}
