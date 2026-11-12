// @author Seok Kyun. Choi.
// @since 2026-11-12
package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

type apiHit struct{ Method, Path, Query, Body string }

func fakeAPI(t *testing.T) (*httptest.Server, *[]apiHit) {
	t.Helper()
	var hits []apiHit
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		hits = append(hits, apiHit{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, string(b)})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func allowFile(t *testing.T, content string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "allow.yaml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(guard.SetPathForTest(p))
}

func runAPI(t *testing.T, srv *httptest.Server, args ...string) (string, error) {
	t.Helper()
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfgPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"--agent", "--config", cfgPath, "--host", srv.URL, "--token", "dummy", "api"}, args...))
	err := cmd.Execute()
	return out.String(), err
}

func TestAPIGetRuns(t *testing.T) {
	allowFile(t, "")
	srv, hits := fakeAPI(t)
	out, err := runAPI(t, srv, "projects/group%2Frepo/pipelines", "-f", "status=failed")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(*hits) != 1 {
		t.Fatalf("hits = %+v", *hits)
	}
	h := (*hits)[0]
	if h.Method != "GET" || h.Path != "/api/v4/projects/group%2Frepo/pipelines" || h.Query != "status=failed" {
		t.Errorf("hit = %+v", h)
	}
	if !strings.Contains(out, `"ok": true`) {
		t.Errorf("out = %s", out)
	}
}

func TestAPIValuePathsBlockedEvenForGet(t *testing.T) {
	allowFile(t, "gitlab-cli:\n  - api POST\n")
	srv, hits := fakeAPI(t)
	for _, p := range []string{
		"projects/1/variables", "projects/group%2Frepo/variables/KEY", "groups/2/variables",
		"groups/2/variables/KEY", "admin/ci/variables", "admin/ci/variables/KEY",
		"projects/1/triggers", "projects/1/triggers/3", "/api/v4/projects/1/variables",
		"projects/1/pipeline_schedules/4", "projects/1/pipeline_schedules/4/variables",
		"projects/1/pipeline_schedules/4/variables/K", "projects/1/pipelines/9/variables",
		"projects/1/variables.json", "projects/1/pipeline_schedules/4.json",
		"projects/1/pipelines/9/variables.json",
		"projects/1/terraform/state/prod", "projects/1/terraform/state/prod/versions/3",
		"projects/1/secure_files/5/download",
	} {
		_, err := runAPI(t, srv, p)
		if err == nil || !strings.Contains(err.Error(), "노출") {
			t.Errorf("%s: want blocked, got %v", p, err)
		}
	}
	if len(*hits) != 0 {
		t.Errorf("blocked path reached the API: %+v", *hits)
	}
}

func TestAPIWriteMethodsClosedByDefault(t *testing.T) {
	allowFile(t, "")
	srv, hits := fakeAPI(t)
	for _, m := range []string{"POST", "PUT", "PATCH"} {
		if _, err := runAPI(t, srv, "projects/1/issues", "-X", m); !guard.IsNotAllowed(err) {
			t.Errorf("%s: want NotAllowedError, got %v", m, err)
		}
	}
	if len(*hits) != 0 {
		t.Errorf("closed call reached the API: %+v", *hits)
	}
}

func TestAPIPutOpenedByAllowFile(t *testing.T) {
	allowFile(t, "gitlab-cli:\n  - api PUT\n")
	srv, hits := fakeAPI(t)
	in := filepath.Join(t.TempDir(), "b.json")
	if err := os.WriteFile(in, []byte(`{"title":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := runAPI(t, srv, "projects/1/issues/2", "-X", "PUT", "--input", in); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(*hits) != 1 || (*hits)[0].Method != "PUT" || strings.TrimSpace((*hits)[0].Body) != `{"title":"x"}` {
		t.Errorf("hits = %+v", *hits)
	}
	if _, err := runAPI(t, srv, "projects/1/issues/2", "-X", "POST"); !guard.IsNotAllowed(err) {
		t.Errorf("POST: want closed, got %v", err)
	}
}

func TestAPIDeleteNeverOpens(t *testing.T) {
	allowFile(t, "gitlab-cli:\n  - api DELETE\n")
	srv, hits := fakeAPI(t)
	if _, err := runAPI(t, srv, "projects/1", "-X", "DELETE"); err == nil {
		t.Fatal("DELETE must fail")
	}
	if len(*hits) != 0 {
		t.Errorf("DELETE reached the API: %+v", *hits)
	}
}

func TestAPIRejectsHostEscape(t *testing.T) {
	allowFile(t, "")
	srv, hits := fakeAPI(t)
	for _, p := range []string{"https://evil.example/x", "//evil.example/x", "///evil.example/x"} {
		if _, err := runAPI(t, srv, p); err == nil {
			t.Errorf("%s: want error", p)
		}
	}
	if len(*hits) != 0 {
		t.Errorf("hits = %+v", *hits)
	}
}
