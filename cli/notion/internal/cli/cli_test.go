// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

const id1 = "11111111-2222-3333-4444-555555555555"

type req struct {
	Method, Path, Query, Auth, Version string
	Body                               map[string]any
}

// fake는 요청을 기록하고 resp를 돌려주는 가짜 Notion 서버다.
func fake(t *testing.T, status int, resp string) (*httptest.Server, *[]req) {
	t.Helper()
	var got []req
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		rq := req{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Auth: r.Header.Get("Authorization"), Version: r.Header.Get("Notion-Version")}
		if len(b) > 0 {
			_ = json.Unmarshal(b, &rq.Body)
		}
		got = append(got, rq)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func noEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"NOTION_CLI_PROFILE", "NOTION_CLI_TOKEN", "NOTION_CLI_URL", "NOTION_CLI_CONFIG_DATA", "NOTION_CLI_AGENT_MODE", "NOTION_CLI_VERSION", "NOTION_CLI_OUTPUT", "NOTION_CLI_TIMEOUT"} {
		t.Setenv(k, "")
	}
	t.Setenv("HOME", t.TempDir())
	t.Cleanup(guard.SetPathForTest(filepath.Join(t.TempDir(), "allow.yaml")))
}

func cfgFor(t *testing.T, url string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte("default:\n  url: "+url+"\n  token: secret_tok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func runCfg(t *testing.T, cfgPath string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(append([]string{"--config", cfgPath, "--agent"}, args...))
	err := cmd.Execute()
	return out.String(), err
}

func run(t *testing.T, url string, args ...string) (string, error) {
	return runCfg(t, cfgFor(t, url), args...)
}

type envelope struct {
	Status string
	Data   json.RawMessage
	Meta   struct {
		Total     int
		Truncated bool
	}
}

func parse(t *testing.T, out string) envelope {
	t.Helper()
	var e envelope
	if err := json.Unmarshal([]byte(out), &e); err != nil || e.Status != "success" {
		t.Fatalf("envelope = %q (%v)", out, err)
	}
	return e
}

func allow(t *testing.T, ops ...string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "allow.yaml")
	body := "notion-cli:\n"
	for _, o := range ops {
		body += "  - " + o + "\n"
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(guard.SetPathForTest(p))
}

func TestCommandsRegistered(t *testing.T) {
	noEnv(t)
	want := []string{"auth login", "auth status", "auth logout", "search", "page get", "page create", "page update", "page property",
		"page archive", "page restore", "block get", "block children", "block append", "block update", "block archive", "block restore",
		"database get", "database query", "database add-row", "database create", "database update", "database archive", "database restore",
		"comment list", "comment create", "user list", "user get", "user me", "api"}
	root := newRootCmd()
	for _, p := range want {
		c, _, err := root.Find(strings.Fields(p))
		if err != nil || c == root || c.Name() != strings.Fields(p)[len(strings.Fields(p))-1] {
			t.Errorf("command %q not found: %v", p, err)
		}
	}
}

func TestNoTokenIsAuthError(t *testing.T) {
	noEnv(t)
	p := filepath.Join(t.TempDir(), "c.yaml")
	_ = os.WriteFile(p, []byte("default: {}\n"), 0o600)
	_, err := runCfg(t, p, "search")
	if err == nil || cliutil.ExitCode(err) != 2 {
		t.Fatalf("err=%v exit=%d", err, cliutil.ExitCode(err))
	}
	var buf bytes.Buffer
	cliutil.PrintAgentError(&buf, err)
	if !strings.Contains(buf.String(), `"code": "auth"`) {
		t.Errorf("envelope = %s", buf.String())
	}
}

func TestSearch(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"list","results":[{"object":"page","id":"p1","properties":{"Name":{"type":"title","title":[{"plain_text":"회의록"}]}}}],"has_more":true,"next_cursor":"c2"}`)
	out, err := run(t, srv.URL, "search", "회의", "--type", "page", "--sort", "descending", "--limit", "10")
	if err != nil {
		t.Fatal(err)
	}
	e := parse(t, out)
	var data struct {
		Results    []struct{ ID string }
		HasMore    bool   `json:"has_more"`
		NextCursor string `json:"next_cursor"`
	}
	_ = json.Unmarshal(e.Data, &data)
	if len(data.Results) != 1 || !data.HasMore || data.NextCursor != "c2" || !e.Meta.Truncated {
		t.Errorf("data = %s", e.Data)
	}
	r := (*got)[0]
	if r.Method != "POST" || r.Path != "/v1/search" || r.Auth != "Bearer secret_tok" || r.Version != "2022-06-28" {
		t.Errorf("request = %+v", r)
	}
	if r.Body["query"] != "회의" || r.Body["page_size"] != float64(10) {
		t.Errorf("body = %v", r.Body)
	}
}

func TestSearchAllFollowsCursor(t *testing.T) {
	noEnv(t)
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if n == 1 {
			_, _ = w.Write([]byte(`{"results":[{"id":"a"}],"has_more":true,"next_cursor":"x"}`))
			return
		}
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), `"start_cursor":"x"`) {
			t.Errorf("second body = %s", b)
		}
		_, _ = w.Write([]byte(`{"results":[{"id":"b"}],"has_more":false}`))
	}))
	defer srv.Close()
	out, err := run(t, srv.URL, "search", "--all")
	if err != nil {
		t.Fatal(err)
	}
	if e := parse(t, out); e.Meta.Total != 2 || n != 2 {
		t.Errorf("total=%d calls=%d", e.Meta.Total, n)
	}
}

func TestListLimitRange(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{}`)
	_, err := run(t, srv.URL, "search", "--limit", "500")
	if err == nil || cliutil.ExitCode(err) != 3 || len(*got) != 0 {
		t.Errorf("err=%v calls=%d", err, len(*got))
	}
}

func TestPageCreateUnderDatabase(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"page","id":"new"}`)
	_, err := run(t, srv.URL, "page", "create", "--parent-database", id1, "--title", "할 일", "--properties", `{"Status":{"select":{"name":"Todo"}}}`)
	if err != nil {
		t.Fatal(err)
	}
	r := (*got)[0]
	if r.Method != "POST" || r.Path != "/v1/pages" {
		t.Errorf("request = %+v", r)
	}
	if r.Body["parent"].(map[string]any)["database_id"] != id1 {
		t.Errorf("parent = %v", r.Body["parent"])
	}
	props := r.Body["properties"].(map[string]any)
	if props["Status"] == nil || props["Name"] == nil {
		t.Errorf("properties = %v", props)
	}
}

func TestPageCreateValidation(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{}`)
	for _, args := range [][]string{
		{"page", "create", "--title", "x"},
		{"page", "create", "--parent-page", id1, "--parent-database", id1, "--title", "x"},
		{"page", "create", "--parent-page", id1},
		{"page", "create", "--parent-page", id1, "--properties", "not json"},
		{"page", "create", "--parent-page", id1, "--title", "x", "--children", `{"a":1}`},
	} {
		_, err := run(t, srv.URL, args...)
		if err == nil || cliutil.ExitCode(err) != 3 {
			t.Errorf("%v: err=%v exit=%d", args, err, cliutil.ExitCode(err))
		}
	}
	if len(*got) != 0 {
		t.Errorf("requests sent: %d", len(*got))
	}
}

func TestPageUpdateAndProperty(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"page","id":"p"}`)
	if _, err := run(t, srv.URL, "page", "update", id1, "--title", "새 제목"); err != nil {
		t.Fatal(err)
	}
	r := (*got)[0]
	if r.Method != "PATCH" || r.Path != "/v1/pages/"+id1 || r.Body["properties"].(map[string]any)["title"] == nil {
		t.Errorf("update = %+v", r)
	}
	if _, err := run(t, srv.URL, "page", "property", id1, "abc"); err != nil || (*got)[1].Path != "/v1/pages/"+id1+"/properties/abc" {
		t.Errorf("property: %v %+v", err, (*got)[1])
	}
	if _, err := run(t, srv.URL, "page", "get", id1); err != nil || (*got)[2].Method != "GET" {
		t.Errorf("get: %v", err)
	}
}

func TestArchiveBlockedByDefault(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{}`)
	for _, kind := range []string{"page", "block", "database"} {
		_, err := run(t, srv.URL, kind, "archive", id1, "--yes")
		if err == nil || !guard.IsNotAllowed(err) || cliutil.ExitCode(err) != 7 {
			t.Errorf("%s archive: err=%v exit=%d", kind, err, cliutil.ExitCode(err))
		}
		if err != nil && !strings.Contains(err.Error(), kind+" archive") {
			t.Errorf("%s archive message = %v", kind, err)
		}
	}
	if len(*got) != 0 {
		t.Errorf("requests sent while blocked: %d", len(*got))
	}
}

func TestArchiveAllowedByAllowFile(t *testing.T) {
	noEnv(t)
	allow(t, "page archive", "block archive", "database archive")
	srv, got := fake(t, 200, `{"object":"page","id":"p","archived":true}`)
	for _, c := range []struct{ kind, path string }{{"page", "/v1/pages/"}, {"block", "/v1/blocks/"}, {"database", "/v1/databases/"}} {
		if _, err := run(t, srv.URL, c.kind, "archive", id1, "--yes"); err != nil {
			t.Fatalf("%s: %v", c.kind, err)
		}
		r := (*got)[len(*got)-1]
		if r.Method != "PATCH" || r.Path != c.path+id1 || r.Body["archived"] != true {
			t.Errorf("%s request = %+v", c.kind, r)
		}
	}
}

func TestArchiveNonInteractiveNeedsYes(t *testing.T) {
	noEnv(t)
	allow(t, "page archive")
	srv, got := fake(t, 200, `{}`)
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetIn(strings.NewReader("y\n"))
	cmd.SetArgs([]string{"--config", cfgFor(t, srv.URL), "page", "archive", id1})
	err := cmd.Execute()
	if err == nil || cliutil.ExitCode(err) != 3 || len(*got) != 0 {
		t.Errorf("err=%v calls=%d", err, len(*got))
	}
}

func TestRestoreNeedsNoAllow(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"id":"p"}`)
	if _, err := run(t, srv.URL, "page", "restore", id1); err != nil || (*got)[0].Body["archived"] != false {
		t.Errorf("restore: %v %+v", err, *got)
	}
}

func TestBlockAppendText(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"list","results":[{"object":"block","id":"b","type":"paragraph"}],"has_more":false}`)
	if _, err := run(t, srv.URL, "block", "append", id1, "--text", "첫 줄", "--text", "둘째 줄"); err != nil {
		t.Fatal(err)
	}
	r := (*got)[0]
	kids := r.Body["children"].([]any)
	if r.Method != "PATCH" || r.Path != "/v1/blocks/"+id1+"/children" || len(kids) != 2 || kids[0].(map[string]any)["type"] != "paragraph" {
		t.Errorf("request = %+v", r)
	}
	if _, err := run(t, srv.URL, "block", "append", id1); err == nil || cliutil.ExitCode(err) != 3 {
		t.Errorf("no input accepted: %v", err)
	}
}

func TestBlockUpdateText(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"id":"b"}`)
	if _, err := run(t, srv.URL, "block", "update", id1, "--text", "새 글", "--type", "heading_1"); err != nil {
		t.Fatal(err)
	}
	if (*got)[0].Body["heading_1"] == nil {
		t.Errorf("body = %v", (*got)[0].Body)
	}
	if _, err := run(t, srv.URL, "block", "update", id1, "--text", "x"); err == nil {
		t.Error("--text without --type accepted")
	}
}

func TestBlockChildren(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"list","results":[],"has_more":false}`)
	if _, err := run(t, srv.URL, "block", "children", id1, "--limit", "5", "--cursor", "k"); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[0]; r.Path != "/v1/blocks/"+id1+"/children" || r.Query != "page_size=5&start_cursor=k" {
		t.Errorf("request = %+v", r)
	}
}

func TestDatabaseQuery(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"list","results":[{"object":"page","id":"r"}],"has_more":false}`)
	if _, err := run(t, srv.URL, "database", "query", id1, "--filter", `{"property":"Done","checkbox":{"equals":true}}`, "--sorts", `[{"property":"Name","direction":"ascending"}]`); err != nil {
		t.Fatal(err)
	}
	r := (*got)[0]
	if r.Method != "POST" || r.Path != "/v1/databases/"+id1+"/query" || r.Body["filter"] == nil || r.Body["sorts"] == nil {
		t.Errorf("request = %+v", r)
	}
	if _, err := run(t, srv.URL, "db", "query", id1, "--filter", "{bad"); err == nil || cliutil.ExitCode(err) != 3 {
		t.Errorf("bad filter: %v", err)
	}
}

func TestDatabaseAddRowCreateUpdate(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"id":"x"}`)
	if _, err := run(t, srv.URL, "database", "add-row", id1, "--title", "행", "--title-property", "Task"); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[0]; r.Path != "/v1/pages" || r.Body["properties"].(map[string]any)["Task"] == nil {
		t.Errorf("add-row = %+v", r)
	}
	if _, err := run(t, srv.URL, "database", "create", "--parent-page", id1, "--title", "DB"); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[1]; r.Path != "/v1/databases" || r.Body["properties"] == nil || r.Body["parent"].(map[string]any)["page_id"] != id1 {
		t.Errorf("create = %+v", r)
	}
	if _, err := run(t, srv.URL, "database", "update", id1, "--description", "설명"); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[2]; r.Method != "PATCH" || r.Body["description"] == nil {
		t.Errorf("update = %+v", r)
	}
	if _, err := run(t, srv.URL, "database", "update", id1); err == nil {
		t.Error("empty update accepted")
	}
}

func TestComments(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"list","results":[{"object":"comment","id":"c","rich_text":[{"plain_text":"hi"}]}],"has_more":false}`)
	if _, err := run(t, srv.URL, "comment", "list", id1); err != nil || (*got)[0].Query != "block_id="+id1+"&page_size=100" {
		t.Errorf("list: %v %+v", err, (*got)[0])
	}
	if _, err := run(t, srv.URL, "comment", "create", "안녕", "--page", id1); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[1]; r.Method != "POST" || r.Path != "/v1/comments" || r.Body["parent"] == nil {
		t.Errorf("create = %+v", r)
	}
	if _, err := run(t, srv.URL, "comment", "create", "x"); err == nil {
		t.Error("no parent accepted")
	}
}

func TestUsers(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"user","id":"u","name":"봇"}`)
	for i, a := range [][]string{{"user", "me"}, {"user", "get", id1}} {
		if _, err := run(t, srv.URL, a...); err != nil {
			t.Fatal(err)
		}
		_ = i
	}
	if (*got)[0].Path != "/v1/users/me" || (*got)[1].Path != "/v1/users/"+id1 {
		t.Errorf("paths = %+v", *got)
	}
}

func TestAPIAuthErrorMapping(t *testing.T) {
	noEnv(t)
	srv, _ := fake(t, 401, `{"object":"error","status":401,"code":"unauthorized","message":"API token is invalid."}`)
	_, err := run(t, srv.URL, "user", "me")
	if err == nil || cliutil.ExitCode(err) != 2 || strings.Contains(err.Error(), "secret_tok") {
		t.Errorf("err=%v exit=%d", err, cliutil.ExitCode(err))
	}
	srv, _ = fake(t, 404, `{"code":"object_not_found","message":"x"}`)
	if _, err = run(t, srv.URL, "page", "get", id1); cliutil.ExitCode(err) != 4 {
		t.Errorf("404 exit = %d", cliutil.ExitCode(err))
	}
	srv, _ = fake(t, 429, `{"code":"rate_limited","message":"x"}`)
	if _, err = run(t, srv.URL, "page", "get", id1); cliutil.ExitCode(err) != 5 {
		t.Errorf("429 exit = %d", cliutil.ExitCode(err))
	}
}

func TestAPICommandGate(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"list","results":[]}`)
	if out, err := run(t, srv.URL, "api", "users", "-f", "page_size=1"); err != nil {
		t.Fatal(err)
	} else {
		parse(t, out)
	}
	if r := (*got)[0]; r.Method != "GET" || r.Path != "/v1/users" || r.Query != "page_size=1" {
		t.Errorf("GET = %+v", r)
	}
	if _, err := run(t, srv.URL, "api", "v1/users"); err != nil || (*got)[1].Path != "/v1/users" {
		t.Errorf("v1 path: %v %+v", err, (*got)[1])
	}
	before := len(*got)
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		_, err := run(t, srv.URL, "api", "v1/pages", "-X", m)
		if err == nil || cliutil.ExitCode(err) != 7 {
			t.Errorf("%s: err=%v exit=%d", m, err, cliutil.ExitCode(err))
		}
	}
	if len(*got) != before {
		t.Error("blocked api call reached the server")
	}
	allow(t, "api POST")
	if _, err := run(t, srv.URL, "api", "v1/search", "-X", "POST", "--input", "-"); err != nil && cliutil.ExitCode(err) == 7 {
		t.Errorf("allowed POST blocked: %v", err)
	}
	if _, err := run(t, srv.URL, "api", "v1/pages", "-X", "DELETE"); err == nil || cliutil.ExitCode(err) != 7 {
		t.Errorf("DELETE opened by allow file: %v", err)
	}
	if _, err := run(t, srv.URL, "api", "https://evil.example/x"); err == nil {
		t.Error("absolute URL accepted")
	}
}

func TestAuthLoginStatusLogout(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"user","id":"b","name":"내 통합","type":"bot","bot":{"workspace_name":"우리 팀"}}`)
	cfgPath := filepath.Join(t.TempDir(), "sub", "config.yaml")

	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetIn(strings.NewReader("secret_new\n"))
	cmd.SetArgs([]string{"--config", cfgPath, "--url", srv.URL, "--agent", "auth", "login", "--token-stdin"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "secret_new") {
		t.Errorf("token echoed: %s", out.String())
	}
	if r := (*got)[0]; r.Path != "/v1/users/me" || r.Auth != "Bearer secret_new" {
		t.Errorf("verify request = %+v", r)
	}
	st, err := os.Stat(cfgPath)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("config file: %v %v", err, st)
	}
	saved, _ := os.ReadFile(cfgPath)
	if !strings.Contains(string(saved), "secret_new") {
		t.Errorf("saved = %s", saved)
	}

	// status — url 은 저장되지 않았으니 플래그로 준다.
	out.Reset()
	cmd = newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--config", cfgPath, "--url", srv.URL, "--agent", "auth", "status"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var st1 struct {
		LoggedIn       bool `json:"logged_in"`
		Bot, Workspace string
	}
	_ = json.Unmarshal(parse(t, out.String()).Data, &st1)
	if !st1.LoggedIn || st1.Bot != "내 통합" || st1.Workspace != "우리 팀" {
		t.Errorf("status = %+v", st1)
	}

	// logout
	out.Reset()
	cmd = newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--config", cfgPath, "--agent", "auth", "logout"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	saved, _ = os.ReadFile(cfgPath)
	if strings.Contains(string(saved), "secret_new") {
		t.Errorf("token still saved: %s", saved)
	}
	statusOut, err2 := runCfg(t, cfgPath, "auth", "status")
	if err2 != nil {
		t.Fatal(err2)
	}
	var st2 struct {
		LoggedIn bool `json:"logged_in"`
	}
	_ = json.Unmarshal(parse(t, statusOut).Data, &st2)
	if st2.LoggedIn {
		t.Error("still logged in after logout")
	}
}

func TestAuthLoginRejectedTokenIsNotSaved(t *testing.T) {
	noEnv(t)
	srv, _ := fake(t, 401, `{"code":"unauthorized","message":"API token is invalid."}`)
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--config", cfgPath, "--url", srv.URL, "auth", "login", "--token", "bad"})
	err := cmd.Execute()
	if err == nil || cliutil.ExitCode(err) != 2 {
		t.Errorf("err=%v exit=%d", err, cliutil.ExitCode(err))
	}
	if _, serr := os.Stat(cfgPath); serr == nil {
		t.Error("config written for a rejected token")
	}
}

func TestAuthLoginRefusedWithConfigDataEnv(t *testing.T) {
	noEnv(t)
	t.Setenv("NOTION_CLI_CONFIG_DATA", "default:\n  token: t\n")
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	for _, args := range [][]string{{"auth", "login", "--token", "x", "--no-verify"}, {"auth", "logout"}} {
		_, err := runCfg(t, cfgPath, args...)
		if err == nil || cliutil.ExitCode(err) != 2 || !strings.Contains(err.Error(), "NOTION_CLI_CONFIG_DATA") {
			t.Errorf("%v: err=%v", args, err)
		}
	}
	if _, err := os.Stat(cfgPath); err == nil {
		t.Error("config written despite env")
	}
}

func TestTokenFromEnv(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{"object":"user","id":"b"}`)
	t.Setenv("NOTION_CLI_TOKEN", "secret_env")
	t.Setenv("NOTION_CLI_URL", srv.URL)
	if _, err := runCfg(t, filepath.Join(t.TempDir(), "none.yaml"), "user", "me"); err != nil {
		t.Fatal(err)
	}
	if (*got)[0].Auth != "Bearer secret_env" {
		t.Errorf("auth = %q", (*got)[0].Auth)
	}
}

func TestHelpListsEveryCommand(t *testing.T) {
	noEnv(t)
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"auth", "search", "page", "block", "database", "comment", "user", "api"} {
		if !strings.Contains(out.String(), "\n  "+c+" ") {
			t.Errorf("help lacks %q:\n%s", c, out.String())
		}
	}
}

func TestHumanListIsTable(t *testing.T) {
	noEnv(t)
	srv, _ := fake(t, 200, `{"object":"list","results":[{"object":"page","id":"p1","last_edited_time":"2026-12-01","properties":{"Name":{"type":"title","title":[{"plain_text":"회의록"}]}}}],"has_more":false}`)
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--config", cfgFor(t, srv.URL), "search"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "TITLE") || !strings.Contains(s, "회의록") || !strings.Contains(s, "p1") {
		t.Errorf("table = %q", s)
	}
}

func TestDatabaseUpdateNullPropertyBlockedByDefault(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{}`)
	_, err := run(t, srv.URL, "database", "update", id1, "--properties", `{"Old":null}`, "--yes")
	if err == nil || !guard.IsNotAllowed(err) || cliutil.ExitCode(err) != 7 {
		t.Fatalf("err=%v exit=%d", err, cliutil.ExitCode(err))
	}
	if !strings.Contains(err.Error(), "database update --remove-property") {
		t.Errorf("message = %v", err)
	}
	if len(*got) != 0 {
		t.Errorf("requests sent while blocked: %d", len(*got))
	}
}

func TestDatabaseUpdateNullPropertyAllowed(t *testing.T) {
	noEnv(t)
	allow(t, "database update --remove-property")
	srv, got := fakeDB(t, 200, dbSchema)
	if _, err := run(t, srv.URL, "database", "update", id1, "--properties", `{"Old":null,"New":{"rich_text":{}}}`, "--yes"); err != nil {
		t.Fatal(err)
	}
	if m := methods(*got); m != "GET,PATCH" {
		t.Fatalf("requests = %s", m)
	}
	props := (*got)[1].Body["properties"].(map[string]any)
	if v, ok := props["Old"]; !ok || v != nil {
		t.Errorf("properties = %+v", props)
	}
}

func TestDatabaseUpdateWithoutNullGoesThrough(t *testing.T) {
	noEnv(t)
	srv, got := fakeDB(t, 200, dbSchema)
	if _, err := run(t, srv.URL, "database", "update", id1, "--properties", `{"Status":{"select":{}}}`); err != nil {
		t.Fatal(err)
	}
	if m := methods(*got); m != "GET,PATCH" {
		t.Errorf("requests = %+v", *got)
	}
}

func TestBlockUpdateContentRejectsArchiveKeys(t *testing.T) {
	noEnv(t)
	srv, got := fake(t, 200, `{}`)
	for _, c := range []string{`{"archived":true}`, `{"in_trash":true}`, `{"paragraph":{"rich_text":[]},"archived":false}`} {
		_, err := run(t, srv.URL, "block", "update", id1, "--content", c)
		if err == nil || cliutil.ExitCode(err) != 3 {
			t.Errorf("%s: err=%v exit=%d", c, err, cliutil.ExitCode(err))
		}
		if err != nil && !strings.Contains(err.Error(), "block archive") {
			t.Errorf("%s: 안내 없음: %v", c, err)
		}
	}
	if len(*got) != 0 {
		t.Errorf("requests sent: %d", len(*got))
	}
}
