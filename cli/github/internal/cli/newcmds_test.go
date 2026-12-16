package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

var editBody string

type hit struct{ Method, Path string }

// fakeGitHub serves the few endpoints release/secret need under /api/v3/.
func fakeGitHub(t *testing.T) (*httptest.Server, *[]hit) {
	t.Helper()
	var hits []hit
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/api/v3")
		p = strings.TrimPrefix(p, "/api/uploads")
		hits = append(hits, hit{r.Method, p})
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == "GET" && p == "/repos/o/r/actions/secrets":
			_, _ = w.Write([]byte(`{"total_count":1,"secrets":[{"name":"TOKEN","created_at":"2026-01-02T03:04:05Z","updated_at":"2026-01-03T03:04:05Z"}]}`))
		case r.Method == "GET" && p == "/repos/o/r/releases/tags/v1":
			_, _ = w.Write([]byte(`{"id":7,"tag_name":"v1","assets":[{"id":70,"name":"a.txt"}]}`))
		case r.Method == "PATCH" && p == "/repos/o/r/releases/7":
			var in map[string]any
			_ = json.NewDecoder(r.Body).Decode(&in)
			b, _ := json.Marshal(in)
			editBody = string(b)
			_, _ = w.Write([]byte(`{"id":7,"tag_name":"v1","name":"n","body":"new body","assets":[]}`))
		case r.Method == "GET" && p == "/repos/o/r/releases/7":
			_, _ = w.Write([]byte(`{"id":7,"tag_name":"v1","assets":[{"id":71,"name":"a.txt"},{"id":72,"name":"b.txt"}]}`))
		case r.Method == "DELETE" && p == "/repos/o/r/releases/assets/70":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == "POST" && p == "/repos/o/r/releases/7/assets":
			_, _ = w.Write([]byte(`{"id":99,"name":"` + r.URL.Query().Get("name") + `"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func runRoot(t *testing.T, srvURL string, args ...string) (string, error) {
	t.Helper()
	return runRootWithConfig(t, srvURL, "", args...)
}

// runRootWithConfig is runRoot with extra lines under the config's default: block.
func runRootWithConfig(t *testing.T, srvURL, extra string, args ...string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfg, []byte("default:\n  token: dummy\n  host: \""+srvURL+"/\"\n"+extra), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", dir)
	t.Setenv("GITHUB_CLI_PROFILE", "")
	cmd := newRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"--config", cfg, "--repo", "o/r", "--agent"}, args...))
	err := cmd.Execute()
	return out.String(), err
}

func allow(t *testing.T, lines string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "allow.yaml")
	if err := os.WriteFile(p, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(guard.SetPathForTest(p))
}

func TestSecretListNamesOnly(t *testing.T) {
	srv, _ := fakeGitHub(t)
	out, err := runRoot(t, srv.URL, "secret", "list")
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Data []map[string]string `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if len(env.Data) != 1 || env.Data[0]["name"] != "TOKEN" || env.Data[0]["updated_at"] != "2026-01-03T03:04:05Z" {
		t.Errorf("unexpected: %s", out)
	}
}

func TestReleaseUploadExistingNameRefusedWithoutClobber(t *testing.T) {
	allow(t, "")
	srv, hits := fakeGitHub(t)
	f := filepath.Join(t.TempDir(), "a.txt")
	_ = os.WriteFile(f, []byte("x"), 0o600)
	_, err := runRoot(t, srv.URL, "release", "upload", "v1", f)
	if err == nil || !strings.Contains(err.Error(), "이미 있습니다") {
		t.Fatalf("want already-exists error, got %v", err)
	}
	for _, h := range *hits {
		if h.Method != "GET" {
			t.Errorf("write request sent: %+v", h)
		}
	}
}

func TestReleaseUploadClobberClosedByDefault(t *testing.T) {
	allow(t, "")
	srv, hits := fakeGitHub(t)
	f := filepath.Join(t.TempDir(), "a.txt")
	_ = os.WriteFile(f, []byte("x"), 0o600)
	_, err := runRoot(t, srv.URL, "release", "upload", "v1", f, "--clobber")
	if !guard.IsNotAllowed(err) {
		t.Fatalf("want NotAllowedError, got %v", err)
	}
	if len(*hits) != 0 {
		t.Errorf("closed command reached the API: %+v", *hits)
	}
}

func TestReleaseUploadClobberAllowedReplaces(t *testing.T) {
	allow(t, "github-cli:\n  - release upload --clobber\n")
	srv, hits := fakeGitHub(t)
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	_ = os.WriteFile(a, []byte("x"), 0o600)
	_ = os.WriteFile(b, []byte("y"), 0o600)
	if _, err := runRoot(t, srv.URL, "release", "upload", "v1", a, b, "--clobber"); err != nil {
		t.Fatal(err)
	}
	var seq []string
	for _, h := range *hits {
		if h.Method != "GET" {
			seq = append(seq, h.Method+" "+h.Path)
		}
	}
	want := []string{"DELETE /repos/o/r/releases/assets/70", "POST /repos/o/r/releases/7/assets", "POST /repos/o/r/releases/7/assets"}
	if strings.Join(seq, "|") != strings.Join(want, "|") {
		t.Errorf("writes = %v, want %v", seq, want)
	}
}

func TestAPIOnlyGET(t *testing.T) {
	srv, hits := fakeGitHub(t)
	if _, err := runRoot(t, srv.URL, "api", "repos/{owner}/{repo}/actions/secrets"); err != nil {
		t.Fatal(err)
	}
	for _, h := range *hits {
		if h.Method != "GET" {
			t.Errorf("api sent %s", h.Method)
		}
	}
}

func TestReleaseEditBody(t *testing.T) {
	srv, hits := fakeGitHub(t)
	editBody = ""
	out, err := runRoot(t, srv.URL, "release", "edit", "v1", "--notes", "new body")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "new body") {
		t.Errorf("출력에 본문이 없다: %s", out)
	}
	if editBody != `{"body":"new body"}` {
		t.Errorf("PATCH 본문 = %s, 본문만 보내야 한다", editBody)
	}
	if got := (*hits)[len(*hits)-1]; got.Method != "PATCH" {
		t.Errorf("마지막 요청 = %v", got)
	}
}

func TestReleaseEditNeedsSomething(t *testing.T) {
	srv, _ := fakeGitHub(t)
	if _, err := runRoot(t, srv.URL, "release", "edit", "v1"); err == nil {
		t.Fatal("옵션 없이 성공하면 안 된다")
	}
	if _, err := runRoot(t, srv.URL, "release", "edit", "v1", "--notes", "a", "--notes-file", "x"); err == nil {
		t.Fatal("notes와 notes-file 동시는 거부해야 한다")
	}
}
