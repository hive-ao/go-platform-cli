package cli

import (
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
		hits = append(hits, apiHit{r.Method, strings.TrimPrefix(r.URL.Path, "/api/v3"), r.URL.RawQuery, string(b)})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func TestAPIGetRuns(t *testing.T) {
	allow(t, "")
	srv, hits := fakeAPI(t)
	out, err := runRoot(t, srv.URL, "api", "repos/{owner}/{repo}/issues", "-f", "state=open")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(*hits) != 1 || (*hits)[0].Method != "GET" || (*hits)[0].Path != "/repos/o/r/issues" || (*hits)[0].Query != "state=open" {
		t.Errorf("hits = %+v", *hits)
	}
	if !strings.Contains(out, `"ok": true`) {
		t.Errorf("out = %s", out)
	}
}

func TestAPIWriteMethodsClosedByDefault(t *testing.T) {
	allow(t, "")
	srv, hits := fakeAPI(t)
	for _, m := range []string{"POST", "PUT", "PATCH"} {
		_, err := runRoot(t, srv.URL, "api", "repos/o/r/issues", "-X", m)
		if !guard.IsNotAllowed(err) {
			t.Errorf("%s: want NotAllowedError, got %v", m, err)
		}
	}
	if len(*hits) != 0 {
		t.Errorf("closed call reached the API: %+v", *hits)
	}
}

func TestAPIPostOpenedByAllowFile(t *testing.T) {
	allow(t, "github-cli:\n  - api POST\n")
	srv, hits := fakeAPI(t)
	in := filepath.Join(t.TempDir(), "b.json")
	if err := os.WriteFile(in, []byte(`{"title":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := runRoot(t, srv.URL, "api", "repos/o/r/issues", "-X", "POST", "--input", in); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(*hits) != 1 || (*hits)[0].Method != "POST" || strings.TrimSpace((*hits)[0].Body) != `{"title":"x"}` {
		t.Errorf("hits = %+v", *hits)
	}
	// 열린 것은 POST뿐이다.
	if _, err := runRoot(t, srv.URL, "api", "repos/o/r/issues", "-X", "PATCH"); !guard.IsNotAllowed(err) {
		t.Errorf("PATCH: want closed, got %v", err)
	}
}

func TestAPIDeleteNeverOpens(t *testing.T) {
	allow(t, "github-cli:\n  - api DELETE\n")
	srv, hits := fakeAPI(t)
	if _, err := runRoot(t, srv.URL, "api", "repos/o/r", "-X", "DELETE"); err == nil {
		t.Fatal("DELETE must fail")
	}
	if len(*hits) != 0 {
		t.Errorf("DELETE reached the API: %+v", *hits)
	}
}

func TestAPIRejectsHostEscape(t *testing.T) {
	allow(t, "")
	srv, hits := fakeAPI(t)
	for _, p := range []string{"https://evil.example/x", "//evil.example/x", "///evil.example/x"} {
		if _, err := runRoot(t, srv.URL, "api", p); err == nil {
			t.Errorf("%s: want error", p)
		}
	}
	if len(*hits) != 0 {
		t.Errorf("hits = %+v", *hits)
	}
}

func TestAPIPaginateOnlyGet(t *testing.T) {
	allow(t, "github-cli:\n  - api POST\n")
	srv, hits := fakeAPI(t)
	if _, err := runRoot(t, srv.URL, "api", "repos/o/r/issues", "-X", "POST", "--paginate"); err == nil {
		t.Error("--paginate with POST: want error")
	}
	if len(*hits) != 0 {
		t.Errorf("hits = %+v", *hits)
	}
}
