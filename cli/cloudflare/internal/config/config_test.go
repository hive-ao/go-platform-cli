// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func flagsFor(path, profile string) *pflag.FlagSet {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.String("config", path, "")
	fs.String("profile", profile, "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	return fs
}

func noEnv(string) string { return "" }

func TestSaveAndLoadProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	if err := SaveProfile(path, "default", "tok-a", ""); err != nil {
		t.Fatal(err)
	}
	if err := SaveProfile(path, "work", "tok-b", "acct1"); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", st.Mode().Perm())
	}

	cfg, err := Load(flagsFor(path, ""))
	if err != nil {
		t.Fatal(err)
	}
	p, err := cfg.ActiveProfile(noEnv)
	if err != nil || p.APIToken != "tok-a" {
		t.Fatalf("default profile = %+v, %v", p, err)
	}

	cfg, _ = Load(flagsFor(path, "work"))
	p, err = cfg.ActiveProfile(noEnv)
	if err != nil || p.APIToken != "tok-b" || p.AccountID != "acct1" {
		t.Fatalf("work profile = %+v, %v", p, err)
	}
}

func TestActiveProfileEnvOverrideAndMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	cfg, err := Load(flagsFor(path, "ghost"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.ActiveProfile(noEnv); err == nil {
		t.Error("want error for missing token")
	}
	env := func(k string) string {
		return map[string]string{"CLOUDFLARE_CLI_API_TOKEN": "envtok", "CLOUDFLARE_CLI_ACCOUNT_ID": "envacct"}[k]
	}
	p, err := cfg.ActiveProfile(env)
	if err != nil || p.APIToken != "envtok" || p.AccountID != "envacct" {
		t.Fatalf("env profile = %+v, %v", p, err)
	}
}
