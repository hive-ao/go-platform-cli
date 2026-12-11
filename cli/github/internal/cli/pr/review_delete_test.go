// @author Seok Kyun. Choi.
// @since 2026-12-11
package pr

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

// runReviewDelete runs `pr review delete ...` against a fake GitHub and returns every
// "METHOD path" it saw. allow is the allow.yaml body ("" = no file).
func runReviewDelete(t *testing.T, allow string, args ...string) ([]string, string, error) {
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
		if r.Method == http.MethodGet {
			// 소속 대조용 단건 조회: 댓글은 항상 #7 소속이다.
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"id":99,"pull_request_url":"https://api.github.com/repos/my-org/my-repo/pulls/7"}`)
			return
		}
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
	root := &cobra.Command{Use: "github-cli", SilenceUsage: true, SilenceErrors: true}
	for _, f := range []string{"config", "profile", "repo", "token"} {
		root.PersistentFlags().String(f, "", "")
	}
	for _, f := range []string{"json", "yaml", "agent", "no-color", "debug"} {
		root.PersistentFlags().Bool(f, false, "")
	}
	root.AddCommand(NewCommand())
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(append(strings.Fields("pr review delete"), append(args, "--repo", "my-org/my-repo", "--agent", "--json", "--config", cfgPath)...))
	err := root.Execute()
	mu.Lock()
	defer mu.Unlock()
	return reqs, out.String(), err
}

func TestReviewDeleteClosedWithoutAllowList(t *testing.T) {
	reqs, _, err := runReviewDelete(t, "", "7", "99")
	if !guard.IsNotAllowed(err) {
		t.Fatalf("가드 거절을 기대, got %v", err)
	}
	if len(reqs) != 0 {
		t.Errorf("거절됐는데 API를 불렀다: %v", reqs)
	}
}

func TestReviewDeleteOpenWithAllowList(t *testing.T) {
	reqs, out, err := runReviewDelete(t, "github-cli:\n  - pr review delete\n", "7", "99")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(reqs) != 1 || !strings.HasPrefix(reqs[0], "DELETE ") || !strings.HasSuffix(reqs[0], "/repos/my-org/my-repo/pulls/comments/99") {
		t.Fatalf("요청 = %v, want DELETE .../repos/my-org/my-repo/pulls/comments/99", reqs)
	}
	if !strings.Contains(out, "\"deleted\": true") && !strings.Contains(out, "\"deleted\":true") {
		t.Errorf("결과에 deleted=true가 없다: %s", out)
	}
}

func TestReviewDeleteBadCommentID(t *testing.T) {
	reqs, _, err := runReviewDelete(t, "github-cli:\n  - pr review delete\n", "7", "abc")
	if err == nil || len(reqs) != 0 {
		t.Fatalf("숫자 아닌 ID는 요청 없이 오류여야 한다: err=%v reqs=%v", err, reqs)
	}
}

func TestReviewDeleteRejectsOtherParent(t *testing.T) {
	reqs, _, err := runReviewDelete(t, "github-cli:\n  - pr review delete\n", "8", "99")
	if err == nil || len(reqs) != 0 {
		t.Fatalf("소속이 다른 댓글은 DELETE 없이 오류여야 한다: err=%v reqs=%v", err, reqs)
	}
}
