// @author Seok Kyun. Choi.
// @since 2026-12-11
package discussion

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// runDelete runs `delete ...` against a fake GitLab and returns every
// "METHOD path" it saw. allow is the allow.yaml body ("" = no file).
func runDelete(t *testing.T, allow string, args ...string) ([]string, string, error) {
	t.Helper()
	allowPath := filepath.Join(t.TempDir(), "allow.yaml")
	if allow != "" {
		if err := os.WriteFile(allowPath, []byte(allow), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(guard.SetPathForTest(allowPath))

	var mu sync.Mutex
	var reqs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs = append(reqs, r.Method+" "+r.URL.EscapedPath())
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(fmt.Sprintf("default:\n  host: %s\n  token: T\n", srv.URL)), 0o600); err != nil {
		t.Fatal(err)
	}
	root := &cobra.Command{Use: "gitlab-cli", SilenceUsage: true, SilenceErrors: true}
	for _, f := range []string{"config", "profile", "project", "host", "token"} {
		root.PersistentFlags().String(f, "", "")
	}
	for _, f := range []string{"json", "yaml", "agent", "no-color", "debug"} {
		root.PersistentFlags().Bool(f, false, "")
	}
	root.AddCommand(NewCommand())
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(append(strings.Fields("discussion delete"), append(args, "--project", "my-org/my-service", "--agent", "--json", "--config", cfgPath)...))
	err := root.Execute()
	mu.Lock()
	defer mu.Unlock()
	return reqs, out.String(), err
}

func TestDeleteClosedWithoutAllowList(t *testing.T) {
	reqs, _, err := runDelete(t, "", "7", "0123456789abcdef0123456789abcdef01234567", "99")
	if !guard.IsNotAllowed(err) {
		t.Fatalf("가드 거절을 기대, got %v", err)
	}
	if len(reqs) != 0 {
		t.Errorf("거절됐는데 API를 불렀다: %v", reqs)
	}
}

func TestDeleteOpenWithAllowList(t *testing.T) {
	reqs, out, err := runDelete(t, "gitlab-cli:\n  - discussion delete\n", "7", "0123456789abcdef0123456789abcdef01234567", "99")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(reqs) != 1 || reqs[0] != "DELETE /api/v4/projects/my-org%2Fmy-service/merge_requests/7/discussions/0123456789abcdef0123456789abcdef01234567/notes/99" {
		t.Fatalf("요청 = %v, want DELETE /api/v4/projects/my-org%%2Fmy-service/merge_requests/7/discussions/0123456789abcdef0123456789abcdef01234567/notes/99", reqs)
	}
	if !strings.Contains(out, "\"deleted\": true") && !strings.Contains(out, "\"deleted\":true") {
		t.Errorf("결과에 deleted=true가 없다: %s", out)
	}
}

func TestDeleteBadID(t *testing.T) {
	reqs, _, err := runDelete(t, "gitlab-cli:\n  - discussion delete\n", "7", "0123456789abcdef0123456789abcdef01234567", "x")
	if err == nil || len(reqs) != 0 {
		t.Fatalf("숫자 아닌 ID는 요청 없이 오류여야 한다: err=%v reqs=%v", err, reqs)
	}
}

func TestDeleteBadDiscussionID(t *testing.T) {
	for _, id := range []string{"abc123", "../x", "0123456789ABCDEF0123456789ABCDEF01234567"} {
		reqs, _, err := runDelete(t, "gitlab-cli:\n  - discussion delete\n", "7", id, "99")
		if err == nil || len(reqs) != 0 {
			t.Fatalf("형식이 틀린 디스커션 ID %q는 요청 없이 오류여야 한다: err=%v reqs=%v", id, err, reqs)
		}
	}
}
