// @author Seok Kyun. Choi.
// @since 2026-11-06
package mr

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

const mergedMRJSON = `{"iid":42,"title":"t","state":"merged","source_branch":"f","target_branch":"main","author":{"username":"sk"}}`

// runMerge runs `mr merge ...` against a fake GitLab whose project reports
// mergeMethod, and returns the "METHOD path" of every request.
func runMerge(t *testing.T, mergeMethod string, args ...string) ([]string, error) {
	t.Helper()
	var mu sync.Mutex
	var reqs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs = append(reqs, r.Method+" "+r.URL.EscapedPath())
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "GET" {
			fmt.Fprintf(w, `{"id":1,"merge_method":%q}`, mergeMethod)
			return
		}
		fmt.Fprint(w, mergedMRJSON)
	}))
	defer srv.Close()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(fmt.Sprintf("default:\n  host: %s\n  token: T\n", srv.URL)), 0o600); err != nil {
		t.Fatal(err)
	}
	root := &cobra.Command{Use: "gitlab-cli", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().String("project", "", "")
	root.PersistentFlags().Bool("json", false, "")
	root.PersistentFlags().Bool("yaml", false, "")
	root.PersistentFlags().Bool("agent", false, "")
	root.AddCommand(NewCommand())
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(append([]string{"mr", "merge", "42"}, append(args, "--project", "my-org/my-service", "--agent", "--json", "--config", path)...))
	err := root.Execute()
	return reqs, err
}

func hasMergePUT(reqs []string) bool {
	for _, r := range reqs {
		if strings.HasPrefix(r, "PUT ") && strings.HasSuffix(r, "/merge") {
			return true
		}
	}
	return false
}

func closedGuard(t *testing.T) {
	t.Helper()
	t.Cleanup(guard.SetPathForTest(filepath.Join(t.TempDir(), "none.yaml")))
}

func TestMergeFastForwardProjectMergesWithoutAllowList(t *testing.T) {
	closedGuard(t)
	reqs, err := runMerge(t, "ff")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !hasMergePUT(reqs) {
		t.Errorf("병합 요청이 없다: %v", reqs)
	}
}

func TestMergeNonFastForwardProjectFailsWithoutRequest(t *testing.T) {
	closedGuard(t)
	reqs, err := runMerge(t, "merge")
	if err == nil || !strings.Contains(err.Error(), "--allow-merge-commit") || !strings.Contains(err.Error(), `"merge"`) {
		t.Fatalf("현재 merge_method와 고치는 길을 담은 오류를 기대, got %v", err)
	}
	if hasMergePUT(reqs) {
		t.Errorf("실패했는데 병합 요청이 나갔다: %v", reqs)
	}
}

func TestMergeAllowMergeCommitMergesNonFastForwardProject(t *testing.T) {
	closedGuard(t)
	reqs, err := runMerge(t, "merge", "--allow-merge-commit")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !hasMergePUT(reqs) {
		t.Errorf("병합 요청이 없다: %v", reqs)
	}
}

func TestMergeRemoveSourceBranchClosedByDefault(t *testing.T) {
	closedGuard(t)
	reqs, err := runMerge(t, "ff", "--remove-source-branch")
	if !guard.IsNotAllowed(err) {
		t.Fatalf("NotAllowedError를 기대, got %v", err)
	}
	if len(reqs) != 0 {
		t.Errorf("막혔는데 요청이 나갔다: %v", reqs)
	}
}
