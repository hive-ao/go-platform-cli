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

func TestProfileList_AgentJSONOmitsSecrets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "default:\n  profile: work\n  credentials_file: /SECRET/d.json\nprofiles:\n  work:\n    credentials_file: /SECRET/w.json\n    default_property: \"222\"\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	root := &cobra.Command{Use: "ga4-cli"}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().String("credentials-file", "", "")
	root.PersistentFlags().String("property", "", "")
	root.PersistentFlags().Bool("json", false, "")
	root.PersistentFlags().Bool("yaml", false, "")
	root.PersistentFlags().Bool("agent", false, "")
	root.AddCommand(NewCommand())

	var out bytes.Buffer
	root.SetOut(&out)
	// An unknown --profile must not fail the listing.
	root.SetArgs([]string{"config", "profile", "list", "--agent", "--json", "--config", path, "--profile", "nope"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "SECRET") || strings.Contains(out.String(), "222") {
		t.Errorf("키 경로·속성이 출력에 포함됨: %s", out.String())
	}
	var env struct {
		Status string       `json:"status"`
		Data   []profileRow `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Status != "success" || len(env.Data) != 2 || env.Data[0].Name != "default" || env.Data[1].Name != "work" || env.Data[0].Default || env.Data[1].Default {
		t.Errorf("env = %+v", env)
	}
}
