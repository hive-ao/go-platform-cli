// @author Seok Kyun. Choi.
// @since 2026-10-20
package project

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestArchiveCommands(t *testing.T) {
	tests := []struct {
		name     string
		sub      string
		wantPath string
	}{
		{name: "archive", sub: "archive", wantPath: "/api/v4/projects/my-org/my-service/archive"},
		{name: "unarchive", sub: "unarchive", wantPath: "/api/v4/projects/my-org/my-service/unarchive"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"id":1,"name":"my-service","path_with_namespace":"my-org/my-service","web_url":"https://g.example.com/my-org/my-service","visibility":"private","default_branch":"main","archived":true}`)
			}))
			defer srv.Close()

			path := filepath.Join(t.TempDir(), "config.yaml")
			content := fmt.Sprintf("default:\n  host: %s\n  token: T\n", srv.URL)
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}

			root := &cobra.Command{Use: "gitlab-cli"}
			root.PersistentFlags().String("config", "", "")
			root.PersistentFlags().String("profile", "", "")
			root.PersistentFlags().Bool("json", false, "")
			root.PersistentFlags().Bool("yaml", false, "")
			root.PersistentFlags().Bool("agent", false, "")
			root.AddCommand(NewCommand())

			var out bytes.Buffer
			root.SetOut(&out)
			root.SetArgs([]string{"project", tt.sub, "my-org/my-service", "--agent", "--json", "--config", path})
			if err := root.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			if gotMethod != http.MethodPost || gotPath != tt.wantPath {
				t.Errorf("요청 = %s %s, want POST %s", gotMethod, gotPath, tt.wantPath)
			}

			var got struct {
				Status string        `json:"status"`
				Data   projectResult `json:"data"`
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatalf("JSON 파싱 실패: %v (%s)", err, out.String())
			}
			if got.Status != "success" || got.Data.Path != "my-org/my-service" || got.Data.DefaultBranch != "main" || !got.Data.Archived {
				t.Errorf("결과 = %s", out.String())
			}
		})
	}
}

func TestProjectResultString_Archived(t *testing.T) {
	r := projectResult{Name: "svc", Archived: true}
	if !strings.Contains(r.String(), "Archived:       true") {
		t.Errorf("String() = %q, Archived 줄이 없다", r.String())
	}
}
