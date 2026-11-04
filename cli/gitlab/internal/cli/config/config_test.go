// @author Seok Kyun. Choi.
// @since 2026-10-10
package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestProfileList_AgentJSONOmitsToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "default:\n  profile: work\nprofiles:\n  work:\n    host: https://w.example.com\n    token: SECRET-W\n  home:\n    host: https://h.example.com\n    token: SECRET-H\n"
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
	root.SetArgs([]string{"config", "profile", "list", "--agent", "--json", "--config", path, "--profile", "unknown"})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if strings.Contains(out.String(), "SECRET") || strings.Contains(out.String(), "token") {
		t.Errorf("토큰이 출력에 포함됨: %s", out.String())
	}
	var env struct {
		Status string       `json:"status"`
		Data   []profileRow `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("JSON 해석 실패: %v\n%s", err, out.String())
	}
	if env.Status != "success" || len(env.Data) != 2 {
		t.Fatalf("env = %+v", env)
	}
	if env.Data[0].Name != "home" || env.Data[0].Default || env.Data[1].Name != "work" || env.Data[1].Default {
		// --profile unknown이면 기본 표시는 그 이름과 일치하는 프로필이 없어 모두 false다.
		t.Errorf("data = %+v", env.Data)
	}
}
