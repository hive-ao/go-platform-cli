// @author Seok Kyun. Choi.
// @since 2026-10-24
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

type ciReq struct {
	Method, Path string
	Body         map[string]any
}

func runCI(t *testing.T, args ...string) ([]ciReq, string, error) {
	t.Helper()
	var reqs []ciReq
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		rec := ciReq{Method: r.Method, Path: r.URL.EscapedPath()}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &rec.Body)
		}
		reqs = append(reqs, rec)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":1,"path_with_namespace":"my-org/my-service","ci_pipeline_variables_minimum_override_role":"no_one_allowed","restrict_user_defined_variables":true,"ci_config_path":".gitlab-ci.yml","build_timeout":3600,"ci_default_git_depth":20}`)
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
	root.SetArgs(append(append([]string{"project", "ci"}, args...), "--agent", "--json", "--config", path))
	err := root.Execute()
	return reqs, out.String(), err
}

func TestCIUpdateSendsOverrideRole(t *testing.T) {
	reqs, out, err := runCI(t, "update", "my-org/my-service", "--pipeline-variables-minimum-override-role", "no_one_allowed")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(reqs) != 1 || reqs[0].Method != "PUT" || reqs[0].Path != "/api/v4/projects/my-org%2Fmy-service" {
		t.Fatalf("요청 = %+v", reqs)
	}
	if reqs[0].Body["ci_pipeline_variables_minimum_override_role"] != "no_one_allowed" || len(reqs[0].Body) != 1 {
		t.Errorf("본문 = %v, want 주 필드 하나만", reqs[0].Body)
	}
	if !strings.Contains(out, `"pipeline_variables_minimum_override_role": "no_one_allowed"`) {
		t.Errorf("결과 = %s", out)
	}
}

func TestCIView(t *testing.T) {
	reqs, out, err := runCI(t, "view", "my-org/my-service")
	if err != nil || len(reqs) != 1 || reqs[0].Method != "GET" || !strings.Contains(out, `"build_timeout_seconds": 3600`) {
		t.Errorf("err=%v reqs=%+v out=%s", err, reqs, out)
	}
}

func TestCIUpdateInvalidNeverCallsAPI(t *testing.T) {
	tests := [][]string{
		{"update", "my-org/my-service"},
		{"update", "my-org/my-service", "--pipeline-variables-minimum-override-role", "admin"},
		{"update", "my-org/my-service", "--build-timeout", "0"},
		{"update", "my-org/my-service", "--default-git-depth", "-1"},
	}
	for _, args := range tests {
		reqs, _, err := runCI(t, args...)
		if err == nil || len(reqs) != 0 {
			t.Errorf("%v: err=%v reqs=%+v", args, err, reqs)
		}
	}
}
