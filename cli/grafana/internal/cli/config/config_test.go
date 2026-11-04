// @author Seok Kyun. Choi.
// @since 2026-10-17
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

func TestProfileList_AgentJSONOmitsTokens(t *testing.T) {
	t.Setenv("GRAFANA_CLI_PROFILE", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "default:\n  profile: ops\n  host: https://legacy.example.com\n  token: SECRET-D\nprofiles:\n  ops:\n    host: https://ops.example.com\n    token: SECRET-O\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	root := &cobra.Command{Use: "grafana-cli"}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().Bool("json", false, "")
	root.PersistentFlags().Bool("yaml", false, "")
	root.PersistentFlags().Bool("agent", false, "")
	root.AddCommand(NewCommand())

	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"config", "profile", "list", "--agent", "--json", "--config", path})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "SECRET") || strings.Contains(strings.ToLower(out.String()), "token") {
		t.Errorf("토큰이 출력에 포함됨: %s", out.String())
	}
	var env struct {
		Status string       `json:"status"`
		Data   []profileRow `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Status != "success" || len(env.Data) != 2 || env.Data[0].Name != "default" || env.Data[0].Default || !env.Data[1].Default || env.Data[1].Host != "https://ops.example.com" {
		t.Errorf("env = %+v", env)
	}
}
