// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func newFlags(args ...string) *pflag.FlagSet {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("credentials-file", "", "")
	fs.String("property", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		panic(err)
	}
	return fs
}

func TestLoadPriority(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	yaml := "default:\n  credentials_file: /yaml/key.json\n  default_property: \"111\"\n"
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(newFlags("--config", path))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.CredentialsFile != "/yaml/key.json" || cfg.Default.Property != "111" || cfg.Default.Timeout != 30 {
		t.Errorf("yaml values: %+v", cfg.Default)
	}

	t.Setenv("GA4_CLI_PROPERTY", "222")
	cfg, _ = Load(newFlags("--config", path))
	if cfg.Default.Property != "222" {
		t.Errorf("env should beat yaml, got %q", cfg.Default.Property)
	}

	cfg, _ = Load(newFlags("--config", path, "--property", "333", "--agent"))
	if cfg.Default.Property != "333" || !cfg.Agent.Enabled {
		t.Errorf("flag should beat env, got %+v agent=%v", cfg.Default, cfg.Agent.Enabled)
	}
}

func TestResolvePropertyAndSaveDefault(t *testing.T) {
	c := &Config{}
	if _, err := c.ResolveProperty(""); err == nil {
		t.Error("expected error without any property")
	}
	c.Default.Property = "properties/1"
	if p, _ := c.ResolveProperty(" 2 "); p != "2" {
		t.Errorf("override should win, got %q", p)
	}
	if p, _ := c.ResolveProperty(""); p != "properties/1" {
		t.Errorf("default expected, got %q", p)
	}

	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	if err := SaveDefault(path, "/k.json", "9"); err != nil {
		t.Fatal(err)
	}
	if err := SaveDefault(path, "", "10"); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(newFlags("--config", path))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.CredentialsFile != "/k.json" || cfg.Default.Property != "10" {
		t.Errorf("SaveDefault should merge: %+v", cfg.Default)
	}
}
