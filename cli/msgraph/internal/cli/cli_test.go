// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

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
	t.Setenv("M365_CLI_HOME", dir)
	for _, k := range []string{"M365_CLI_CONFIG_DATA", "M365_CLI_CLIENT_ID", "M365_CLI_CLIENT_SECRET", "M365_CLI_TENANT",
		"M365_CLI_PROFILE", "M365_CLI_REFRESH_TOKEN", "M365_CLI_OUTPUT", "M365_CLI_AGENT_MODE"} {
		t.Setenv(k, "")
	}
	// No allow file: every guarded command is closed unless a test opens it.
	t.Cleanup(guard.SetPathForTest(filepath.Join(dir, "no-allow.yaml")))
	return dir
}

func allow(t *testing.T, dir string, ops ...string) {
	t.Helper()
	body := "m365-cli:\n"
	for _, o := range ops {
		body += "  - " + o + "\n"
	}
	p := filepath.Join(dir, "allow.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(guard.SetPathForTest(p))
}

type call struct{ Method, Path, Query, Body string }

// fake points every command at an httptest server instead of Graph.
func fake(t *testing.T, h func(c call, w http.ResponseWriter)) *[]call {
	t.Helper()
	var got []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		c := call{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, string(b)}
		got = append(got, c)
		w.Header().Set("Content-Type", "application/json")
		h(c, w)
	}))
	t.Cleanup(srv.Close)
	orig := cliutil.NewClient
	t.Cleanup(func() { cliutil.NewClient = orig })
	cliutil.NewClient = func(context.Context, *config.Config) (*msgraph.Client, error) {
		return msgraph.NewClient(msgraph.Options{HTTPClient: srv.Client(), Endpoint: srv.URL + "/v1.0", Tokens: msgraph.StaticToken("t"), RetryWait: -1})
	}
	return &got
}

func neverConnect(t *testing.T) {
	t.Helper()
	orig := cliutil.NewClient
	t.Cleanup(func() { cliutil.NewClient = orig })
	cliutil.NewClient = func(context.Context, *config.Config) (*msgraph.Client, error) {
		t.Error("Graph client must not be built")
		return nil, errors.New("unreachable")
	}
}

func replyJSON(body string) func(call, http.ResponseWriter) {
	return func(_ call, w http.ResponseWriter) { _, _ = io.WriteString(w, body) }
}

// envelope decodes an --agent success envelope.
func envelope(t *testing.T, out string) (status string, data map[string]any) {
	t.Helper()
	var env struct {
		Status string
		Data   map[string]any
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return env.Status, env.Data
}

func allCommands(c *cobra.Command, prefix string, out *[]string) {
	for _, s := range c.Commands() {
		p := prefix + " " + s.Name()
		*out = append(*out, strings.TrimSpace(p))
		allCommands(s, p, out)
	}
}

func TestCommandTreeHasEveryAreaAndNoDelete(t *testing.T) {
	var paths []string
	allCommands(NewRootCmd(), "", &paths)
	joined := " " + strings.Join(paths, " | ") + " "
	for _, want := range []string{"mail list", "mail draft send", "mail send", "calendar event respond", "todo task done", "drive upload", "drive share", "onenote page create", "auth login", "auth export", "config init", "api"} {
		if !strings.Contains(joined, " "+want+" ") {
			t.Errorf("missing command %q", want)
		}
	}
	for _, p := range paths {
		for _, seg := range strings.Fields(p) {
			switch seg {
			case "delete", "remove", "rm", "destroy", "purge", "empty":
				t.Errorf("destructive command name: %s", p)
			}
		}
	}
	out, _, err := run(t, "--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"mail", "calendar", "todo", "drive", "onenote", "auth", "api", "config"} {
		if !strings.Contains(out, a) {
			t.Errorf("--help lacks %s", a)
		}
	}
}

func TestMailCommands(t *testing.T) {
	isolate(t)
	got := fake(t, replyJSON(`{"value":[{"id":"m1","subject":"Hi","isRead":false,"receivedDateTime":"2026-12-10T01:00:00Z","from":{"emailAddress":{"address":"a@x.com"}}}],"id":"m1","subject":"Hi"}`))
	out, _, err := run(t, "--agent", "mail", "list", "--folder", "inbox", "--unread", "--limit", "5")
	if err != nil {
		t.Fatal(err)
	}
	st, data := envelope(t, out)
	if st != "success" || len(data["messages"].([]any)) != 1 {
		t.Fatalf("list: %s", out)
	}
	if (*got)[0].Path != "/v1.0/me/mailFolders/inbox/messages" {
		t.Fatalf("path: %+v", (*got)[0])
	}
	// human table
	out, _, err = run(t, "mail", "list")
	if err != nil || !strings.Contains(out, "SUBJECT") || !strings.Contains(out, "a@x.com") {
		t.Fatalf("human: %v %s", err, out)
	}
	if _, _, err = run(t, "--agent", "mail", "draft", "create", "--to", "a@x.com,b@x.com", "--subject", "S", "--body", "B"); err != nil {
		t.Fatal(err)
	}
	last := (*got)[len(*got)-1]
	if last.Method != "POST" || last.Path != "/v1.0/me/messages" || !strings.Contains(last.Body, "b@x.com") {
		t.Fatalf("draft: %+v", last)
	}
	if _, _, err = run(t, "--agent", "mail", "draft", "update", "m1", "--subject", "S2"); err != nil {
		t.Fatal(err)
	}
	if last = (*got)[len(*got)-1]; last.Method != "PATCH" || !strings.Contains(last.Body, `"subject":"S2"`) {
		t.Fatalf("update: %+v", last)
	}
	for _, args := range [][]string{{"mail", "folders"}, {"mail", "view", "m1"}, {"mail", "attachments", "m1"}, {"mail", "reply", "m1", "--all"},
		{"mail", "mark", "m1", "--read"}, {"mail", "move", "m1", "--to", "archive"}, {"mail", "folder", "create", "F"}} {
		if _, _, err := run(t, append([]string{"--agent"}, args...)...); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
	if _, _, err := run(t, "mail", "mark", "m1"); err == nil {
		t.Error("mark needs --read or --unread")
	}
	if _, _, err := run(t, "mail", "draft", "update", "m1"); err == nil {
		t.Error("empty update must fail")
	}
}

func TestMailSendIsGuarded(t *testing.T) {
	dir := isolate(t)
	neverConnect(t)
	for _, args := range [][]string{
		{"mail", "send", "--to", "a@x.com", "--subject", "s", "--body", "b"},
		{"mail", "draft", "send", "m1"},
	} {
		_, _, err := run(t, args...)
		if !guard.IsNotAllowed(err) {
			t.Errorf("%v: want not_allowed, got %v", args, err)
		}
		if code := cliutil.ExitCode(err); code != 8 {
			t.Errorf("exit %d", code)
		}
	}
	var b bytes.Buffer
	cliutil.PrintAgentError(&b, &guard.NotAllowedError{Bin: "m365-cli", Op: "mail send"})
	if !strings.Contains(b.String(), `"not_allowed"`) {
		t.Fatalf("envelope: %s", b.String())
	}

	allow(t, dir, "mail send", "mail draft send")
	got := fake(t, replyJSON(`{}`))
	if _, _, err := run(t, "--agent", "mail", "send", "--to", "a@x.com", "--subject", "s", "--body", "b"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := run(t, "--agent", "mail", "draft", "send", "m1"); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 2 || (*got)[0].Path != "/v1.0/me/sendMail" || (*got)[1].Path != "/v1.0/me/messages/m1/send" {
		t.Fatalf("calls: %+v", *got)
	}
	if _, _, err := run(t, "mail", "send", "--subject", "s"); err == nil || cliutil.ExitCode(err) != 3 {
		t.Fatalf("missing --to: %v", err)
	}
}

func TestCalendarCommands(t *testing.T) {
	dir := isolate(t)
	got := fake(t, replyJSON(`{"value":[{"id":"e1","subject":"Sync","start":{"dateTime":"2026-12-10T00:00:00"},"end":{"dateTime":"2026-12-10T01:00:00"}}],"id":"e1","subject":"Sync"}`))
	out, _, err := run(t, "--agent", "calendar", "events", "--from", "2026-12-10T00:00:00+09:00", "--to", "2026-12-11T00:00:00+09:00")
	if err != nil {
		t.Fatal(err)
	}
	if _, d := envelope(t, out); len(d["events"].([]any)) != 1 || (*got)[0].Path != "/v1.0/me/calendarView" {
		t.Fatalf("events: %s %+v", out, (*got)[0])
	}
	if _, _, err := run(t, "calendar", "events", "--from", "2026-12-10T00:00:00Z"); err == nil {
		t.Error("--from without --to must fail")
	}
	if _, _, err := run(t, "calendar", "events", "--from", "bad", "--to", "bad"); err == nil || cliutil.ExitCode(err) != 3 {
		t.Errorf("bad time: %v", err)
	}
	args := []string{"--agent", "calendar", "event", "create", "--subject", "S", "--start", "2026-12-10T09:00:00+09:00", "--end", "2026-12-10T10:00:00+09:00"}
	if _, _, err := run(t, args...); err != nil { // no attendee: not guarded
		t.Fatal(err)
	}
	n := len(*got)
	_, _, err = run(t, append(args, "--attendee", "a@x.com")...)
	if !guard.IsNotAllowed(err) || len(*got) != n {
		t.Fatalf("invite must be guarded: %v", err)
	}
	allow(t, dir, "calendar event create --attendee", "calendar event respond")
	if _, _, err := run(t, append(args, "--attendee", "a@x.com")...); err != nil {
		t.Fatal(err)
	}
	if _, _, err := run(t, "--agent", "calendar", "event", "respond", "e1", "--accept", "--comment", "ok"); err != nil {
		t.Fatal(err)
	}
	if last := (*got)[len(*got)-1]; last.Path != "/v1.0/me/events/e1/accept" || !strings.Contains(last.Body, `"comment":"ok"`) {
		t.Fatalf("respond: %+v", last)
	}
	if _, _, err := run(t, "calendar", "event", "respond", "e1"); err == nil || guard.IsNotAllowed(err) {
		t.Errorf("respond without choice: %v", err)
	}
	for _, a := range [][]string{{"calendar", "list"}, {"calendar", "event", "view", "e1"}, {"calendar", "event", "update", "e1", "--subject", "N"}} {
		if _, _, err := run(t, append([]string{"--agent"}, a...)...); err != nil {
			t.Errorf("%v: %v", a, err)
		}
	}
}

func TestRespondNeedsAllowFileEvenWithValidChoice(t *testing.T) {
	isolate(t)
	neverConnect(t)
	if _, _, err := run(t, "calendar", "event", "respond", "e1", "--decline"); !guard.IsNotAllowed(err) {
		t.Fatalf("%v", err)
	}
}

func TestTodoCommands(t *testing.T) {
	isolate(t)
	got := fake(t, replyJSON(`{"value":[{"id":"t1","title":"T","status":"notStarted"}],"id":"t1","title":"T","status":"notStarted"}`))
	for _, a := range [][]string{
		{"todo", "lists"}, {"todo", "list", "create", "L"}, {"todo", "list", "rename", "l1", "N"}, {"todo", "tasks", "l1", "--status", "completed"},
		{"todo", "task", "view", "l1", "t1"}, {"todo", "task", "create", "l1", "--title", "T", "--due", "2026-12-25", "--importance", "high"},
		{"todo", "task", "update", "l1", "t1", "--title", "T2", "--due", "2026-12-26"}, {"todo", "task", "done", "l1", "t1"}, {"todo", "task", "reopen", "l1", "t1"},
	} {
		out, _, err := run(t, append([]string{"--agent"}, a...)...)
		if err != nil {
			t.Fatalf("%v: %v", a, err)
		}
		if st, _ := envelope(t, out); st != "success" {
			t.Errorf("%v: %s", a, out)
		}
	}
	want := []string{"GET /v1.0/me/todo/lists", "POST /v1.0/me/todo/lists", "PATCH /v1.0/me/todo/lists/l1", "GET /v1.0/me/todo/lists/l1/tasks",
		"GET /v1.0/me/todo/lists/l1/tasks/t1", "POST /v1.0/me/todo/lists/l1/tasks", "PATCH /v1.0/me/todo/lists/l1/tasks/t1", "PATCH /v1.0/me/todo/lists/l1/tasks/t1", "PATCH /v1.0/me/todo/lists/l1/tasks/t1"}
	for i, w := range want {
		if g := (*got)[i].Method + " " + (*got)[i].Path; g != w {
			t.Errorf("%d: %s want %s", i, g, w)
		}
	}
	if !strings.Contains((*got)[7].Body, "completed") || !strings.Contains((*got)[8].Body, "notStarted") {
		t.Errorf("done/reopen bodies: %s | %s", (*got)[7].Body, (*got)[8].Body)
	}
	for _, a := range [][]string{{"todo", "task", "create", "l1"}, {"todo", "task", "create", "l1", "--title", "x", "--due", "12/25"}, {"todo", "task", "update", "l1", "t1"}} {
		if _, _, err := run(t, a...); err == nil || cliutil.ExitCode(err) != 3 {
			t.Errorf("%v: want usage error, got %v", a, err)
		}
	}
}

func TestDriveCommands(t *testing.T) {
	dir := isolate(t)
	got := fake(t, func(c call, w http.ResponseWriter) {
		if c.Method == "GET" && strings.HasSuffix(c.Path, "/content") {
			_, _ = io.WriteString(w, "FILEDATA")
			return
		}
		_, _ = io.WriteString(w, `{"value":[{"id":"i1","name":"a.txt","size":3}],"id":"i1","name":"a.txt","link":{"webUrl":"https://1drv.ms/x","type":"view","scope":"organization"}}`)
	})
	for _, a := range [][]string{{"drive", "info"}, {"drive", "ls"}, {"drive", "ls", "/docs"}, {"drive", "view", "/a.txt"}, {"drive", "search", "q"},
		{"drive", "mkdir", "/", "new"}, {"drive", "move", "i1", "--name", "b.txt"}, {"drive", "permissions", "i1"}} {
		if _, _, err := run(t, append([]string{"--agent"}, a...)...); err != nil {
			t.Errorf("%v: %v", a, err)
		}
	}
	// upload
	local := filepath.Join(dir, "up.txt")
	_ = os.WriteFile(local, []byte("hello"), 0o600)
	if _, _, err := run(t, "--agent", "drive", "upload", local, "/docs/"); err != nil {
		t.Fatal(err)
	}
	up := (*got)[len(*got)-1]
	if up.Method != "PUT" || up.Path != "/v1.0/me/drive/root:/docs/up.txt:/content" || up.Body != "hello" || !strings.Contains(up.Query, "conflictBehavior=fail") {
		t.Fatalf("upload: %+v", up)
	}
	n := len(*got)
	if _, _, err := run(t, "drive", "upload", local, "/docs/up.txt", "--overwrite"); !guard.IsNotAllowed(err) || len(*got) != n {
		t.Fatalf("overwrite must be guarded: %v", err)
	}
	// download
	dl := filepath.Join(dir, "dl.txt")
	if _, _, err := run(t, "--agent", "drive", "download", "i1", "-o", dl); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dl); string(b) != "FILEDATA" {
		t.Fatalf("download content: %q", b)
	}
	if _, _, err := run(t, "drive", "download", "i1", "-o", dl); err == nil {
		t.Fatal("must not overwrite an existing local file")
	}
	if _, _, err := run(t, "--agent", "drive", "download", "i1", "-o", dl, "--force"); err != nil {
		t.Fatal(err)
	}
	if out, _, err := run(t, "drive", "download", "i1"); err != nil || out != "FILEDATA" {
		t.Fatalf("stdout download: %q %v", out, err)
	}
	if _, _, err := run(t, "--agent", "drive", "download", "i1"); err == nil || cliutil.ExitCode(err) != 3 {
		t.Fatalf("agent download needs -o: %v", err)
	}
	// share
	if _, _, err := run(t, "drive", "share", "i1"); !guard.IsNotAllowed(err) {
		t.Fatalf("share must be guarded: %v", err)
	}
	allow(t, dir, "drive share", "drive upload --overwrite")
	out, _, err := run(t, "--agent", "drive", "share", "i1", "--type", "edit")
	if err != nil || !strings.Contains(out, "1drv.ms") {
		t.Fatalf("share: %v %s", err, out)
	}
	if last := (*got)[len(*got)-1]; last.Path != "/v1.0/me/drive/items/i1/createLink" || !strings.Contains(last.Body, `"type":"edit"`) {
		t.Fatalf("share call: %+v", last)
	}
	if _, _, err := run(t, "drive", "share", "i1", "--scope", "everyone"); err == nil || cliutil.ExitCode(err) != 3 {
		t.Fatalf("bad scope: %v", err)
	}
	if _, _, err := run(t, "--agent", "drive", "upload", local, "/docs/up.txt", "--overwrite"); err != nil {
		t.Fatal(err)
	}
	if last := (*got)[len(*got)-1]; !strings.Contains(last.Query, "conflictBehavior=replace") {
		t.Fatalf("overwrite: %+v", last)
	}
	if _, _, err := run(t, "drive", "move", "i1"); err == nil || cliutil.ExitCode(err) != 3 {
		t.Fatalf("empty move: %v", err)
	}
}

func TestOneNoteCommands(t *testing.T) {
	isolate(t)
	got := fake(t, func(c call, w http.ResponseWriter) {
		if c.Method == "GET" && strings.HasSuffix(c.Path, "/content") {
			_, _ = io.WriteString(w, "<html>x</html>")
			return
		}
		_, _ = io.WriteString(w, `{"value":[{"id":"p1","title":"P"}],"id":"p1","title":"P"}`)
	})
	for _, a := range [][]string{{"onenote", "notebooks"}, {"onenote", "notebook", "create", "N"}, {"onenote", "sections", "--notebook", "nb"},
		{"onenote", "section", "create", "nb", "S"}, {"onenote", "pages", "--section", "s1"}, {"onenote", "page", "view", "p1"},
		{"onenote", "page", "create", "s1", "--title", "T <1>", "--body", "a & b"}, {"onenote", "page", "append", "p1", "--html", "--body", "<p>x</p>"}} {
		if _, _, err := run(t, append([]string{"--agent"}, a...)...); err != nil {
			t.Errorf("%v: %v", a, err)
		}
	}
	var create, app call
	for _, c := range *got {
		switch {
		case c.Method == "POST" && strings.HasSuffix(c.Path, "/sections/s1/pages"):
			create = c
		case c.Method == "PATCH":
			app = c
		}
	}
	if !strings.Contains(create.Body, "<title>T &lt;1&gt;</title>") || !strings.Contains(create.Body, "<p>a &amp; b</p>") {
		t.Fatalf("page create must escape plain text: %s", create.Body)
	}
	if !strings.Contains(app.Body, `x\u003c/p\u003e`) {
		t.Fatalf("append: %s", app.Body)
	}
	if _, _, err := run(t, "onenote", "page", "append", "p1"); err == nil {
		t.Error("append without body must fail")
	}
}

func TestAPICommandGates(t *testing.T) {
	dir := isolate(t)
	got := fake(t, replyJSON(`{"displayName":"Me"}`))
	out, _, err := run(t, "--agent", "api", "me", "-f", "$select=displayName")
	if err != nil {
		t.Fatal(err)
	}
	if _, d := envelope(t, out); d["displayName"] != "Me" || (*got)[0].Path != "/v1.0/me" {
		t.Fatalf("api get: %s", out)
	}
	if _, _, err := run(t, "api", "v1.0/me/messages"); err != nil || (*got)[1].Path != "/v1.0/me/messages" {
		t.Fatalf("v1.0 prefix: %v %+v", err, (*got)[1])
	}
	n := len(*got)
	if _, _, err := run(t, "api", "-X", "POST", "me/sendMail", "--input", "-"); !guard.IsNotAllowed(err) {
		t.Fatalf("POST must be closed: %v", err)
	}
	if _, _, err := run(t, "api", "-X", "DELETE", "me/messages/x"); !rawIsBlocked(err) {
		t.Fatalf("DELETE must be refused: %v", err)
	}
	if len(*got) != n {
		t.Fatal("blocked calls reached the server")
	}
	allow(t, dir, "api POST", "api DELETE")
	if _, _, err := run(t, "api", "-X", "DELETE", "me/messages/x"); !rawIsBlocked(err) {
		t.Fatalf("DELETE must stay closed even when listed: %v", err)
	}
	body := filepath.Join(dir, "b.json")
	_ = os.WriteFile(body, []byte(`{"a":1}`), 0o600)
	if _, _, err := run(t, "--agent", "api", "-X", "POST", "me/todo/lists", "--input", body); err != nil {
		t.Fatal(err)
	}
	if last := (*got)[len(*got)-1]; last.Method != "POST" || last.Body != `{"a":1}` {
		t.Fatalf("api post: %+v", last)
	}
	if _, _, err := run(t, "api", "https://evil.example/x"); err == nil {
		t.Fatal("absolute URL must be refused")
	}
}

func rawIsBlocked(err error) bool {
	return err != nil && cliutil.ExitCode(err) == 8
}

func TestGraphErrorsMapToExitCodes(t *testing.T) {
	isolate(t)
	for status, want := range map[int]int{401: 2, 403: 7, 404: 4, 429: 5, 400: 3, 500: 1} {
		fake(t, func(_ call, w http.ResponseWriter) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, `{"error":{"code":"X","message":"m"}}`)
		})
		_, _, err := run(t, "mail", "folders")
		if got := cliutil.ExitCode(err); got != want {
			t.Errorf("%d: exit %d want %d (%v)", status, got, want, err)
		}
	}
	var b bytes.Buffer
	cliutil.PrintAgentError(&b, &msgraph.APIError{Status: 404, Code: "ErrorItemNotFound", Message: "gone"})
	if !strings.Contains(b.String(), `"not_found"`) {
		t.Fatalf("%s", b.String())
	}
}

func TestInvalidArgsNeverReachTheServer(t *testing.T) {
	isolate(t)
	neverConnect(t)
	// api validation happens before a client exists; guarded and usage errors too.
	for _, a := range [][]string{{"api", "//host/x"}, {"mail", "move", "m1"}, {"todo", "task", "create", "l1"}} {
		if _, _, err := run(t, a...); err == nil {
			t.Errorf("%v must fail", a)
		}
	}
}
