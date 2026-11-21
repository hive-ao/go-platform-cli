package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	for _, k := range []string{"SONAR_CLI_PROFILE", "SONAR_CLI_TOKEN", "SONAR_CLI_URL", "SONAR_CLI_ORGANIZATION"} {
		t.Setenv(k, "")
	}
	t.Setenv(ConfigDataEnv, "default:\n  url: http://env:9000\n  token: t-env\nprofiles:\n  cloud:\n    url: https://sonarcloud.io\n    token: t-cloud\n    type: cloud\n    organization: my-org\n")
	cfg, err := Load(newFlags("--config", filepath.Join(t.TempDir(), "missing.yaml")))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Profile.URL != "http://env:9000" || cfg.Profile.Token != "t-env" {
		t.Errorf("Profile = %+v", cfg.Profile)
	}
	cfg, err = Load(newFlags("--profile", "cloud"))
	if err != nil || cfg.Profile.Organization != "my-org" || cfg.Profile.Token != "t-cloud" {
		t.Fatalf("cloud: %v %+v", err, cfg)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv(ConfigDataEnv, "default: [secret-xyz\n  : :")
	_, err := Load(newFlags())
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
