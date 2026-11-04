// @author Seok Kyun. Choi.
// @since 2026-10-14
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
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "dooray:\n  profile: work\nprofiles:\n  work:\n    host: https://w.example.com\n    token: SECRET-W\n    adminToken: SECRET-A\n  home:\n    host: https://h.example.com\n    token: SECRET-H\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	root := &cobra.Command{Use: "dooray-cli"}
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
	if env.Status != "success" || len(env.Data) != 2 || env.Data[0].Name != "home" || env.Data[0].Default || !env.Data[1].Default {
		t.Errorf("env = %+v", env)
	}
}
