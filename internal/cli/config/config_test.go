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

func TestProfileList_AgentJSON(t *testing.T) {
	t.Setenv("KAFKA_CLI_PROFILE", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "default:\n  profile: prod\nprofiles:\n  prod:\n    bootstrap_servers: [\"p1:9092\", \"p2:9092\"]\n    client_id: SECRET-ID\n  dev:\n    bootstrap_servers: [\"d1:9092\"]\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	root := &cobra.Command{Use: "kafka-cli"}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().StringSlice("bootstrap-servers", nil, "")
	root.PersistentFlags().String("client-id", "", "")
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
	if strings.Contains(out.String(), "SECRET") {
		t.Errorf("client_id가 출력에 포함됨: %s", out.String())
	}
	var env struct {
		Status string       `json:"status"`
		Data   []profileRow `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if env.Status != "success" || len(env.Data) != 2 || env.Data[0].Name != "dev" || env.Data[1].Name != "prod" {
		t.Fatalf("env = %+v", env)
	}
	if env.Data[0].Default || env.Data[1].Default {
		t.Errorf("--profile nope: no row should be default, got %+v", env.Data)
	}
	if len(env.Data[1].BootstrapServers) != 2 {
		t.Errorf("prod bootstrap_servers = %v", env.Data[1].BootstrapServers)
	}
}
