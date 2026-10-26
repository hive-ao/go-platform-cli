// @author Seok Kyun. Choi.
// @since 2026-10-26
package project

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

const fullToken = "glptt-0123456789abcdef"

// runTV runs `gitlab-cli project <args>` against a stub server. handler
// answers each request; every request is recorded in the returned slice.
func runTV(t *testing.T, stdin string, handler func(r *http.Request, body map[string]any) (int, string), args ...string) ([]ciReq, string, error) {
	t.Helper()
	var reqs []ciReq
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		rec := ciReq{Method: r.Method, Path: r.URL.EscapedPath()}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &rec.Body)
		}
		reqs = append(reqs, rec)
		code, body := handler(r, rec.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		fmt.Fprint(w, body)
	}))
	defer srv.Close()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(fmt.Sprintf("default:\n  host: %s\n  token: T\n", srv.URL)), 0o600); err != nil {
		t.Fatal(err)
	}

	root := &cobra.Command{Use: "gitlab-cli", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().Bool("json", false, "")
	root.PersistentFlags().Bool("yaml", false, "")
	root.PersistentFlags().Bool("agent", false, "")
	root.AddCommand(NewCommand())

	var out bytes.Buffer
	root.SetOut(&out)
	root.SetIn(strings.NewReader(stdin))
	root.SetArgs(append(append([]string{"project"}, args...), "--config", path))
	err := root.Execute()
	return reqs, out.String(), err
}

const triggerJSON = `{"id":7,"description":"notify","token":"` + fullToken + `","owner":{"username":"sk"}}`

func triggerHandler(r *http.Request, _ map[string]any) (int, string) {
	if r.Method == http.MethodGet {
		return 200, "[" + triggerJSON + "]"
	}
	return 201, triggerJSON
}

func TestTriggerListMasksToken(t *testing.T) {
	reqs, out, err := runTV(t, "", triggerHandler, "trigger", "list", "my-org/svc", "--agent", "--json")
	if err != nil || len(reqs) != 1 {
		t.Fatalf("err=%v reqs=%+v", err, reqs)
	}
	if strings.Contains(out, fullToken) || !strings.Contains(out, "****cdef") {
		t.Errorf("출력 = %s", out)
	}
}

func TestTriggerCreateOutWritesFile0600(t *testing.T) {
	file := filepath.Join(t.TempDir(), "token")
	reqs, out, err := runTV(t, "", triggerHandler, "trigger", "create", "my-org/svc", "--description", "notify", "--out", file, "--agent", "--json")
	if err != nil || len(reqs) != 1 || reqs[0].Body["description"] != "notify" {
		t.Fatalf("err=%v reqs=%+v", err, reqs)
	}
	if strings.Contains(out, fullToken) || !strings.Contains(out, file) {
		t.Errorf("출력 = %s", out)
	}
	got, _ := os.ReadFile(file)
	if string(got) != fullToken {
		t.Errorf("파일 = %q", got)
	}
	if st, _ := os.Stat(file); st.Mode().Perm() != 0o600 {
		t.Errorf("권한 = %v, want 0600", st.Mode().Perm())
	}
}

func TestTriggerCreateRejectsExistingOutBeforeAPI(t *testing.T) {
	file := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(file, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	reqs, _, err := runTV(t, "", triggerHandler, "trigger", "create", "my-org/svc", "--description", "d", "--out", file)
	if err == nil || len(reqs) != 0 {
		t.Errorf("err=%v reqs=%+v", err, reqs)
	}
	if got, _ := os.ReadFile(file); string(got) != "old" {
		t.Errorf("기존 파일이 바뀜: %q", got)
	}
}

func TestTriggerCreateAgentRequiresOut(t *testing.T) {
	reqs, out, err := runTV(t, "", triggerHandler, "trigger", "create", "my-org/svc", "--description", "d", "--agent", "--json")
	if err == nil || len(reqs) != 0 || strings.Contains(out, fullToken) {
		t.Errorf("err=%v reqs=%+v out=%s", err, reqs, out)
	}
}

func TestTriggerCreateHumanWithoutOutShowsToken(t *testing.T) {
	_, out, err := runTV(t, "", triggerHandler, "trigger", "create", "my-org/svc", "--description", "d")
	if err != nil || !strings.Contains(out, fullToken) {
		t.Errorf("err=%v out=%s", err, out)
	}
}

const varJSON = `{"key":"EPH_NOTIFY_TOKEN","value":"s3cret","variable_type":"env_var","protected":true,"masked":true,"raw":true,"environment_scope":"*"}`

// varHandler answers the GET lookup with 404 (missing) or 200 (exists).
func varHandler(exists bool) func(*http.Request, map[string]any) (int, string) {
	return func(r *http.Request, _ map[string]any) (int, string) {
		switch r.Method {
		case http.MethodGet:
			if exists {
				return 200, varJSON
			}
			return 404, `{"message":"404 Variable Not Found"}`
		case http.MethodPost:
			return 201, varJSON
		}
		return 200, varJSON
	}
}

func TestVariableSetCreatesWhenMissing(t *testing.T) {
	reqs, out, err := runTV(t, "", varHandler(false), "variable", "set", "my-org/svc", "EPH_NOTIFY_TOKEN",
		"--value", "s3cret", "--masked", "--protected", "--raw", "--agent", "--json")
	if err != nil || len(reqs) != 2 || reqs[0].Method != "GET" || reqs[1].Method != "POST" {
		t.Fatalf("err=%v reqs=%+v", err, reqs)
	}
	b := reqs[1].Body
	if b["key"] != "EPH_NOTIFY_TOKEN" || b["value"] != "s3cret" || b["environment_scope"] != "*" ||
		b["masked"] != true || b["protected"] != true || b["raw"] != true || b["variable_type"] != "env_var" {
		t.Errorf("본문 = %v", b)
	}
	if strings.Contains(out, "s3cret") || !strings.Contains(out, `"key": "EPH_NOTIFY_TOKEN"`) {
		t.Errorf("출력 = %s", out)
	}
}

func TestVariableSetUpdatesWhenExistingWithScope(t *testing.T) {
	reqs, out, err := runTV(t, "", varHandler(true), "variable", "set", "my-org/svc", "EPH_NOTIFY_TOKEN",
		"--value", "s3cret", "--environment-scope", "prod", "--type", "file", "--agent", "--json")
	if err != nil || len(reqs) != 2 || reqs[1].Method != "PUT" || reqs[1].Path != "/api/v4/projects/my-org%2Fsvc/variables/EPH_NOTIFY_TOKEN" {
		t.Fatalf("err=%v reqs=%+v", err, reqs)
	}
	b := reqs[1].Body
	filter, _ := b["filter"].(map[string]any)
	if b["environment_scope"] != "prod" || filter["environment_scope"] != "prod" || b["variable_type"] != "file" {
		t.Errorf("본문 = %v", b)
	}
	if strings.Contains(out, "s3cret") {
		t.Errorf("출력에 값이 있음: %s", out)
	}
}

func TestVariableSetValueFileStdinTrimsOneNewline(t *testing.T) {
	reqs, _, err := runTV(t, "line\n\n", varHandler(false), "variable", "set", "my-org/svc", "K", "--value-file", "-")
	if err != nil || len(reqs) != 2 || reqs[1].Body["value"] != "line\n" {
		t.Errorf("err=%v reqs=%+v", err, reqs)
	}
}

func TestVariableSetInvalidNeverCallsAPI(t *testing.T) {
	tests := [][]string{
		{"variable", "set", "my-org/svc", "K"},
		{"variable", "set", "my-org/svc", "K", "--value", "a", "--value-file", "-"},
		{"variable", "set", "my-org/svc", "K", "--value", "a", "--type", "bogus"},
		{"variable", "set", "my-org/svc", "K", "--value-file", "/nonexistent/file"},
	}
	for _, args := range tests {
		reqs, _, err := runTV(t, "", varHandler(false), args...)
		if err == nil || len(reqs) != 0 {
			t.Errorf("%v: err=%v reqs=%+v", args, err, reqs)
		}
	}
}

func TestVariableListOmitsValue(t *testing.T) {
	handler := func(*http.Request, map[string]any) (int, string) { return 200, "[" + varJSON + "]" }
	_, out, err := runTV(t, "", handler, "variable", "list", "my-org/svc", "--agent", "--json")
	if err != nil || strings.Contains(out, "s3cret") || !strings.Contains(out, `"key": "EPH_NOTIFY_TOKEN"`) {
		t.Errorf("err=%v out=%s", err, out)
	}
}
