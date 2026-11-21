package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	setEnv(t, nil)
	t.Setenv(ConfigDataEnv, sampleFile)
	cfg, err := Load(newFlags(t, "--config", filepath.Join(t.TempDir(), "missing.yaml")))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Host != "fh" || cfg.User != "fu" || cfg.Password != "fpw" {
		t.Errorf("cfg = %+v", *cfg)
	}
	t.Setenv(EnvHost, "eh")
	cfg, err = Load(newFlags(t))
	if err != nil || cfg.Host != "eh" || cfg.User != "fu" {
		t.Fatalf("override: %v %+v", err, cfg)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	setEnv(t, nil)
	t.Setenv(ConfigDataEnv, "default: [secret-xyz\n  : :")
	_, err := Load(newFlags(t))
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
