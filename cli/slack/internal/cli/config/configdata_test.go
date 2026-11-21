package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func TestInit_RefusesWhenConfigDataEnvSet(t *testing.T) {
	t.Setenv("SLACK_CLI_CONFIG_DATA", "default:\n  bot_token: xoxb-env\n")
	path := filepath.Join(t.TempDir(), "config.yaml")

	root := &cobra.Command{Use: "slack-cli", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().Bool("json", false, "")
	root.PersistentFlags().Bool("yaml", false, "")
	root.PersistentFlags().Bool("agent", false, "")
	root.AddCommand(NewCommand())
	root.SetArgs([]string{"config", "init", "--config", path})

	err := root.Execute()
	if !errors.Is(err, configsrc.ErrReadOnly) {
		t.Fatalf("err = %v, want ErrReadOnly", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Errorf("설정 파일이 만들어졌다: %v", statErr)
	}
}
