package rawapi

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

func allowFile(t *testing.T, content string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "allow.yaml")
	if content != "" {
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(guard.SetPathForTest(p))
}

func parse(t *testing.T, args []string, pathArg, stdin string) (*Request, error) {
	t.Helper()
	fs := pflag.NewFlagSet("api", pflag.ContinueOnError)
	f := Bind(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	return f.Parse(pathArg, strings.NewReader(stdin))
}

func TestParse(t *testing.T) {
	req, err := parse(t, []string{"-X", "post", "-f", "a=1", "-f", "b=x=y"}, "/repos/o/r/issues?state=open", "")
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "POST" || req.Path != "repos/o/r/issues" {
		t.Errorf("method/path = %s %s", req.Method, req.Path)
	}
	if req.Query.Get("a") != "1" || req.Query.Get("b") != "x=y" || req.Query.Get("state") != "open" {
		t.Errorf("query = %v", req.Query)
	}

	req, err = parse(t, nil, "user", "")
	if err != nil || req.Method != "GET" || req.Body != nil {
		t.Errorf("default = %+v %v", req, err)
	}

	for _, p := range []string{"https://evil/x", "//host/x", "///evil.example/x", `\\evil/x`, "a\\b", "/\\evil", "a://b", "", "/", "?a=1"} {
		if _, err := parse(t, nil, p, ""); err == nil {
			t.Errorf("path %q: want error", p)
		}
	}
	if _, err := parse(t, []string{"-f", "novalue"}, "x", ""); err == nil {
		t.Error("-f without =: want error")
	}
	if _, err := parse(t, []string{"-f", "=v"}, "x", ""); err == nil {
		t.Error("-f empty key: want error")
	}
	if _, err := parse(t, []string{"-X", "PO ST"}, "x", ""); err == nil {
		t.Error("bad method: want error")
	}
}

func TestParseInput(t *testing.T) {
	req, err := parse(t, []string{"-X", "POST", "--input", "-"}, "x", `{"a":1}`)
	if err != nil || string(req.Body) != `{"a":1}` {
		t.Fatalf("stdin body = %q %v", req.Body, err)
	}
	file := filepath.Join(t.TempDir(), "b.json")
	if err := os.WriteFile(file, []byte("hi"), 0o600); err != nil {
		t.Fatal(err)
	}
	req, err = parse(t, []string{"-X", "PUT", "--input", file}, "x", "")
	if err != nil || string(req.Body) != "hi" {
		t.Fatalf("file body = %q %v", req.Body, err)
	}
	if _, err := parse(t, []string{"--input", file}, "x", ""); err == nil {
		t.Error("--input with GET: want error")
	}
	if _, err := parse(t, []string{"-X", "POST", "--input", file + ".none"}, "x", ""); err == nil {
		t.Error("missing file: want error")
	}
}

var gitlab = Policy{
	Bin:    "gitlab-cli",
	Prefix: "api/v4",
	Blocked: []Rule{
		{"projects/*/variables", "CI 변수 값"},
		{"projects/*/variables/*", "CI 변수 값"},
		{"admin/ci/variables", "CI 변수 값"},
		{"projects/*/triggers", "트리거 토큰"},
	},
}

func TestCheckMethodGate(t *testing.T) {
	allowFile(t, "gitlab-cli:\n  - api POST\n")
	cases := []struct {
		method string
		ok     bool
		code   bool // blocked with not_allowed
	}{
		{"GET", true, false},
		{"HEAD", true, false},
		{"POST", true, false},
		{"PUT", false, true},
		{"PATCH", false, true},
		{"OPTIONS", false, true},
		{"DELETE", false, true},
	}
	for _, c := range cases {
		err := gitlab.Check(&Request{Method: c.method, Path: "projects/1"})
		if c.ok && err != nil {
			t.Errorf("%s: want allowed, got %v", c.method, err)
		}
		if !c.ok && (err == nil || !IsBlocked(err)) {
			t.Errorf("%s: want blocked, got %v", c.method, err)
		}
	}
}

func TestDeleteNeverOpens(t *testing.T) {
	allowFile(t, "gitlab-cli:\n  - api DELETE\n")
	err := gitlab.Check(&Request{Method: "DELETE", Path: "projects/1"})
	var b *BlockedError
	if !errors.As(err, &b) || b.Code() != "not_allowed" {
		t.Fatalf("DELETE with allow entry: want BlockedError, got %v", err)
	}
}

func TestWriteClosedWithoutFile(t *testing.T) {
	allowFile(t, "")
	err := gitlab.Check(&Request{Method: "POST", Path: "projects/1"})
	if !guard.IsNotAllowed(err) {
		t.Fatalf("want NotAllowedError, got %v", err)
	}
	if !strings.Contains(err.Error(), "api POST") {
		t.Errorf("message lacks op: %v", err)
	}
}

func TestBrokenAllowFileIsNotBlockedError(t *testing.T) {
	allowFile(t, "gitlab-cli: [unterminated")
	err := gitlab.Check(&Request{Method: "POST", Path: "x"})
	if err == nil || IsBlocked(err) {
		t.Fatalf("want a plain read error, got %v", err)
	}
}

func TestValuePaths(t *testing.T) {
	allowFile(t, "gitlab-cli:\n  - api POST\n")
	blocked := []string{
		"projects/1/variables",
		"projects/1/variables/",
		"/projects/1/variables",
		"projects/group%2Frepo/variables",
		"projects/group%2Frepo/variables/KEY",
		"projects/1/vari%61bles",
		"api/v4/projects/1/variables",
		"admin/ci/variables",
		"projects/1/triggers",
		"projects/1/variables.json",
		"projects/1/variables/KEY.json",
		"projects/group%2Frepo/variables.json",
		"api/v4/admin/ci/variables.json",
	}
	for _, p := range blocked {
		for _, m := range []string{"GET", "HEAD"} {
			err := gitlab.Check(&Request{Method: m, Path: p})
			if err == nil || !IsBlocked(err) {
				t.Errorf("%s %s: want blocked, got %v", m, p, err)
			}
		}
	}
	open := []string{
		"projects/1",
		"projects/1/variables/KEY/extra",
		"projects/1/pipelines",
		"projects/variables",
		"groups/1/variables",
		"admin/ci/variable",
		"projects/1/Variables",
		"projects/1/variables.jsonx",
		"projects/1/.json",
	}
	for _, p := range open {
		if err := gitlab.Check(&Request{Method: "GET", Path: p}); err != nil {
			t.Errorf("GET %s: want allowed, got %v", p, err)
		}
	}
	// 경로 규칙은 읽기 메서드에만 건다 — 쓰기는 허용 목록이 정한다.
	if err := gitlab.Check(&Request{Method: "POST", Path: "projects/1/variables"}); err != nil {
		t.Errorf("POST allowed by file: %v", err)
	}
}

func TestPathTricks(t *testing.T) {
	for _, p := range []string{
		"projects/1/x/../variables",
		"projects/1/./variables",
		"projects//1/variables",
		"projects/1/%2e%2e/variables",
		"projects/%zz/variables",
	} {
		if err := gitlab.Check(&Request{Method: "GET", Path: p}); err == nil {
			t.Errorf("%s: want rejected", p)
		}
	}
}

func TestMatchPath(t *testing.T) {
	cases := []struct {
		pat, path string
		want      bool
	}{
		{"a/*/c", "a/b/c", true},
		{"a/*/c", "a/b/b/c", false},
		{"a/*/c", "a/c", false},
		{"a/*/c", "a/g%2Fr/c", true},
		{"a/*", "a/b/c", false},
		{"/a/b/", "a/b", true},
	}
	for _, c := range cases {
		if got := MatchPath(c.pat, c.path); got != c.want {
			t.Errorf("MatchPath(%q,%q) = %v, want %v", c.pat, c.path, got, c.want)
		}
	}
}

func TestCheckName(t *testing.T) {
	allowFile(t, "slack-cli:\n  - api chat.postMessage\n")
	p := Policy{Bin: "slack-cli"}
	isRead := func(n string) bool { return strings.HasSuffix(n, ".history") || n == "auth.test" }
	for name, ok := range map[string]bool{
		"conversations.history": true,
		"auth.test":             true,
		"chat.postMessage":      true, // allow file
		"chat.delete":           false,
		"files.upload":          false,
	} {
		err := p.CheckName(name, isRead)
		if ok && err != nil || !ok && !guard.IsNotAllowed(err) {
			t.Errorf("%s: ok=%v err=%v", name, ok, err)
		}
	}
	if err := p.CheckName(" ", isRead); err == nil {
		t.Error("empty name: want error")
	}
	if err := p.CheckName("conversations.history", nil); !guard.IsNotAllowed(err) {
		t.Errorf("nil isRead: want closed, got %v", err)
	}
}

func TestData(t *testing.T) {
	if j, ok := Data([]byte(`{"a":1}`)).(json.RawMessage); !ok || string(j) != `{"a":1}` {
		t.Errorf("json: %v", j)
	}
	if s, ok := Data([]byte("plain text")).(string); !ok || s != "plain text" {
		t.Errorf("text: %v", s)
	}
	if s, ok := Data(nil).(string); !ok || s != "" {
		t.Errorf("empty: %#v", Data(nil))
	}
}
