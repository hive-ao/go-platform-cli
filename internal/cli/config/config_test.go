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
	t.Setenv("SLACK_CLI_PROFILE", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "default:\n  profile: work\nprofiles:\n  work:\n    bot_token: SECRET-W\n  home:\n    bot_token: SECRET-H\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	root := &cobra.Command{Use: "slack-cli"}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().Bool("json", false, "")
	root.PersistentFlags().Bool("yaml", false, "")
	root.PersistentFlags().Bool("agent", false, "")
	root.AddCommand(NewCommand())

	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"config", "profile", "list", "--agent", "--json", "--config", path, "--profile", "nope"})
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
	if env.Status != "success" || len(env.Data) != 2 || env.Data[0].Name != "home" || env.Data[0].Default || env.Data[1].Name != "work" || env.Data[1].Default {
		t.Errorf("env = %+v", env)
	}
}
