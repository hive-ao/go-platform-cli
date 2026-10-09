// @author Seok Kyun. Choi.
// @since 2026-10-09
package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

const zoneID = "0123456789abcdef0123456789abcdef"

// run executes the CLI against a fake Cloudflare API and returns stdout and the error.
func run(t *testing.T, h http.HandlerFunc, token string, args ...string) (string, error) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	t.Setenv("CLOUDFLARE_CLI_BASE_URL", srv.URL)
	t.Setenv("CLOUDFLARE_CLI_API_TOKEN", token)
	t.Setenv("CLOUDFLARE_CLI_ACCOUNT_ID", "acct1")

	cmd := newRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs(append([]string{"--config", filepath.Join(t.TempDir(), "none.yaml"), "--agent"}, args...))
	err := cmd.Execute()
	return out.String(), err
}

func write(w http.ResponseWriter, status int, result any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": result,
		"result_info": map[string]any{"page": 1, "total_pages": 1, "total_count": 1}})
}

func api(t *testing.T, posts *int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(403)
			_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10000,"message":"Authentication error"}],"result":null}`))
			return
		}
		switch {
		case r.URL.Path == "/zones":
			write(w, 200, []map[string]any{{"id": zoneID, "name": "example.com", "status": "active", "plan": map[string]any{"name": "Free"}}})
		case r.URL.Path == "/zones/"+zoneID:
			write(w, 200, map[string]any{"id": zoneID, "name": "example.com", "status": "active", "plan": map[string]any{"name": "Free"}})
		case r.URL.Path == "/zones/"+zoneID+"/dns_records" && r.Method == "GET":
			if r.URL.Query().Get("name") == "dup.example.com" {
				write(w, 200, []map[string]any{{"id": "r1", "type": "A", "name": "dup.example.com", "content": "1.1.1.1", "ttl": 1}})
				return
			}
			write(w, 200, []map[string]any{})
		case r.URL.Path == "/zones/"+zoneID+"/dns_records" && r.Method == "POST":
			*posts++
			write(w, 200, map[string]any{"id": "r2", "type": "CNAME", "name": "app.example.com", "content": "t.example.net", "ttl": 1})
		case r.URL.Path == "/accounts/acct1/workers/scripts":
			write(w, 200, []map[string]any{{"id": "hello", "modified_on": "2026-10-01T00:00:00Z"}})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(404)
		}
	}
}

func TestListCommandsAgentJSON(t *testing.T) {
	posts := 0
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"zone", "list"}, `"example.com"`},
		{[]string{"worker", "list"}, `"hello"`},
		{[]string{"dns", "list", zoneID}, `"records": []`},
	} {
		out, err := run(t, api(t, &posts), "tok", tc.args...)
		if err != nil || !strings.Contains(out, tc.want) || !strings.Contains(out, `"status": "success"`) {
			t.Errorf("%v: out=%s err=%v", tc.args, out, err)
		}
	}
}

func TestDNSCreateAddsAndRefusesDuplicate(t *testing.T) {
	posts := 0
	out, err := run(t, api(t, &posts), "tok", "dns", "create", zoneID, "--type", "CNAME", "--name", "app", "--content", "t.example.net")
	if err != nil || posts != 1 || !strings.Contains(out, `"r2"`) {
		t.Fatalf("create: out=%s err=%v posts=%d", out, err, posts)
	}

	posts = 0
	_, err = run(t, api(t, &posts), "tok", "dns", "create", zoneID, "--type", "A", "--name", "dup", "--content", "2.2.2.2")
	if err == nil || posts != 0 {
		t.Fatalf("duplicate must fail without POST: err=%v posts=%d", err, posts)
	}
	if code, exit := classifyForTest(err); code != "conflict" || exit != 7 {
		t.Errorf("classify = %s,%d", code, exit)
	}
}

func TestDNSCreateRequiresArgs(t *testing.T) {
	posts := 0
	_, err := run(t, api(t, &posts), "tok", "dns", "create", zoneID, "--type", "A")
	if err == nil || !strings.Contains(err.Error(), "필수") {
		t.Errorf("err = %v", err)
	}
}

func TestFakeCredentialsClassifiedAsAuth(t *testing.T) {
	posts := 0
	_, err := run(t, api(t, &posts), "fake-token", "zone", "list")
	if err == nil {
		t.Fatal("want error")
	}
	if code, exit := classifyForTest(err); code != "auth" || exit != 2 {
		t.Errorf("classify = %s,%d (%v)", code, exit, err)
	}
}

func TestMissingTokenIsAuth(t *testing.T) {
	posts := 0
	_, err := run(t, api(t, &posts), "", "zone", "list")
	if err == nil {
		t.Fatal("want error")
	}
	if code, _ := classifyForTest(err); code != "auth" {
		t.Errorf("code = %s (%v)", code, err)
	}
}
