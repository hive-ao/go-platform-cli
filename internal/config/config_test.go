// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

func TestSelectNameOrder(t *testing.T) {
	withDefault := &Config{Default: Default{Profile: "base"}}
	empty := &Config{}
	tests := []struct {
		name      string
		cfg       *Config
		flag, env string
		want      string
	}{
		{"flag wins", withDefault, "cli", "env", "cli"},
		{"env next", withDefault, "", "env", "env"},
		{"default.profile next", withDefault, "", "", "base"},
		{"fallback default", empty, "", "", "default"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.SelectName(tt.flag, tt.env); got != tt.want {
				t.Errorf("SelectName = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCredentialsMissingIsAuth(t *testing.T) {
	cfg := &Config{Profiles: map[string]*Profile{
		"nosecret": {AccessKeyID: "AKIA", Region: "ap-northeast-2"},
	}}
	for _, name := range []string{"ghost", "nosecret"} {
		_, err := cfg.Credentials(name, "/x/config.yaml")
		var pe *ProfileError
		if !errors.As(err, &pe) || !awscli.IsAuth(err) {
			t.Fatalf("%s: err = %v, want *ProfileError that IsAuth", name, err)
		}
		for _, want := range []string{name, "/x/config.yaml", "aws-ro-cli config init --profile " + name} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: message %q lacks %q", name, err.Error(), want)
			}
		}
	}
}

func TestSaveProfilePreservesOthers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	existing := "default:\n  profile: work\nprofiles:\n  work:\n    access_key_id: A1\n    secret_access_key: S1\n    region: us-east-1\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := SaveProfile(path, "dev", Profile{AccessKeyID: "A2", SecretAccessKey: "S2", Region: "ap-northeast-2"}); err != nil {
		t.Fatal(err)
	}
	// Re-saving keys with an empty region keeps the stored region.
	if err := SaveProfile(path, "work", Profile{AccessKeyID: "A3", SecretAccessKey: "S3"}); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", st.Mode().Perm())
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.Profile != "work" {
		t.Errorf("default.profile = %q, want work (preserved)", cfg.Default.Profile)
	}
	if p := cfg.Profiles["work"]; p == nil || p.AccessKeyID != "A3" || p.Region != "us-east-1" {
		t.Errorf("work = %+v", p)
	}
	if p := cfg.Profiles["dev"]; p == nil || p.SecretAccessKey != "S2" || p.Region != "ap-northeast-2" {
		t.Errorf("dev = %+v", p)
	}
}

func TestSaveProfileFillsDefaultOnlyWhenAbsent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := SaveProfile(path, "dev", Profile{AccessKeyID: "A", SecretAccessKey: "S", Region: "r"}); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.Profile != DefaultProfile {
		t.Errorf("default.profile = %q, want %q", cfg.Default.Profile, DefaultProfile)
	}
}

func TestLoadMissingFileIsEmpty(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "none.yaml"))
	if err != nil || len(cfg.Profiles) != 0 {
		t.Fatalf("Load = %+v, %v", cfg, err)
	}
}
