package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// draftServer is a fake GitHub with draft-release behaviour: by-tag lookup 404s
// for drafts, list returns them, PATCH bodies are recorded.
type draftServer struct {
	mu          sync.Mutex
	drafts      []map[string]any
	patches     []map[string]any
	uploads     int
	uploadDelay time.Duration
	hits        []string
}

func (d *draftServer) handler(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/api/v3")
	p = strings.TrimPrefix(p, "/api/uploads")
	d.mu.Lock()
	d.hits = append(d.hits, r.Method+" "+p)
	d.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == "GET" && strings.HasPrefix(p, "/repos/o/r/releases/tags/"):
		http.NotFound(w, r) // drafts are never found by tag
	case r.Method == "GET" && p == "/repos/o/r/releases":
		_ = json.NewEncoder(w).Encode(d.drafts)
	case r.Method == "GET" && p == "/repos/o/r/releases/7":
		_, _ = w.Write([]byte(`{"id":7,"tag_name":"v2","draft":true,"assets":[{"id":71,"name":"big.bin"}]}`))
	case r.Method == "POST" && p == "/repos/o/r/releases":
		_, _ = w.Write([]byte(`{"id":7,"tag_name":"v2","draft":true}`))
	case r.Method == "POST" && p == "/repos/o/r/releases/7/assets":
		time.Sleep(d.uploadDelay)
		d.mu.Lock()
		d.uploads++
		d.mu.Unlock()
		_, _ = w.Write([]byte(`{"id":71,"name":"` + r.URL.Query().Get("name") + `"}`))
	case r.Method == "PATCH" && p == "/repos/o/r/releases/7":
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		d.mu.Lock()
		d.patches = append(d.patches, in)
		d.mu.Unlock()
		_, _ = w.Write([]byte(`{"id":7,"tag_name":"v2","draft":false,"assets":[]}`))
	default:
		http.NotFound(w, r)
	}
}

func newDraftServer(t *testing.T) (*httptest.Server, *draftServer) {
	t.Helper()
	d := &draftServer{drafts: []map[string]any{{"id": 7, "tag_name": "v2", "draft": true, "name": "v2"}}}
	srv := httptest.NewServer(http.HandlerFunc(d.handler))
	t.Cleanup(srv.Close)
	return srv, d
}

func tmpFile(t *testing.T, name string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestReleaseDraftFlow(t *testing.T) {
	allow(t, "")
	srv, d := newDraftServer(t)
	f := tmpFile(t, "big.bin")
	if _, err := runRoot(t, srv.URL, "release", "create", "v2", "--draft", f); err != nil {
		t.Fatal(err)
	}
	// upload finds the draft by tag (by-tag lookup 404s)
	if _, err := runRoot(t, srv.URL, "release", "upload", "v2", tmpFile(t, "other.bin")); err != nil {
		t.Fatal(err)
	}
	if d.uploads != 2 {
		t.Errorf("uploads = %d, want 2", d.uploads)
	}
	if _, err := runRoot(t, srv.URL, "release", "edit", "v2", "--draft=false", "--latest", "true"); err != nil {
		t.Fatal(err)
	}
	if len(d.patches) != 1 {
		t.Fatalf("patches = %v", d.patches)
	}
	p := d.patches[0]
	if p["draft"] != false || p["make_latest"] != "true" || len(p) != 2 {
		t.Errorf("patch body = %v, want only draft=false and make_latest=true", p)
	}
}

func TestReleaseEditOnlyGivenFieldsSent(t *testing.T) {
	srv, d := newDraftServer(t)
	if _, err := runRoot(t, srv.URL, "release", "edit", "v2", "--title", "T"); err != nil {
		t.Fatal(err)
	}
	if p := d.patches[0]; len(p) != 1 || p["name"] != "T" {
		t.Errorf("patch body = %v", p)
	}
}

func TestReleaseEditTwoDraftsSameTagStops(t *testing.T) {
	srv, d := newDraftServer(t)
	d.drafts = append(d.drafts, map[string]any{"id": 8, "tag_name": "v2", "draft": true, "name": "v2 again"})
	out, err := runRoot(t, srv.URL, "release", "edit", "v2", "--draft=false")
	if err == nil {
		t.Fatalf("want error, got output %s", out)
	}
	if !strings.Contains(err.Error(), "id 7") || !strings.Contains(err.Error(), "id 8") {
		t.Errorf("candidates not listed: %v", err)
	}
	if len(d.patches) != 0 {
		t.Errorf("must not change anything: %v", d.patches)
	}
	if _, err := runRoot(t, srv.URL, "release", "upload", "v2", tmpFile(t, "a.bin")); err == nil || d.uploads != 0 {
		t.Errorf("upload must stop too: err=%v uploads=%d", err, d.uploads)
	}
}

func TestReleaseEditNothingToChange(t *testing.T) {
	srv, _ := newDraftServer(t)
	if _, err := runRoot(t, srv.URL, "release", "edit", "v2"); err == nil {
		t.Error("want error")
	}
	if _, err := runRoot(t, srv.URL, "release", "edit", "v2", "--latest", "maybe"); err == nil {
		t.Error("want error for bad --latest")
	}
}

// An upload whose response arrives later than the general request timeout must
// still succeed (config timeout: 1s, server answers after 1.5s).
func TestReleaseUploadSlowerThanRequestTimeout(t *testing.T) {
	allow(t, "")
	srv, d := newDraftServer(t)
	d.uploadDelay = 1500 * time.Millisecond
	out, err := runRootWithConfig(t, srv.URL, "  timeout: 1\n", "release", "upload", "v2", tmpFile(t, "big.bin"))
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if d.uploads != 1 {
		t.Errorf("uploads = %d", d.uploads)
	}
}
