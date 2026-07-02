// @author Seok Kyun. Choi.
// @since 2026-07-02
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func newTestFlags(t *testing.T) *pflag.FlagSet {
	t.Helper()
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("host", "", "")
	fs.String("token", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	return fs
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("설정 파일 작성 실패: %v", err)
	}
	return path
}

func TestLoad_Defaults(t *testing.T) {
	flags := newTestFlags(t)
	_ = flags.Set("config", filepath.Join(t.TempDir(), "missing.yaml"))

	cfg, err := Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Output.Format != "human" {
		t.Errorf("Output.Format = %q, want %q", cfg.Output.Format, "human")
	}
	if cfg.Default.Timeout != 30 {
		t.Errorf("Default.Timeout = %d, want 30", cfg.Default.Timeout)
	}
}

func TestLoad_HostPriority(t *testing.T) {
	fileHost := "https://from-file.example.com"
	envHost := "https://from-env.example.com"
	flagHost := "https://from-flag.example.com"

	tests := []struct {
		name     string
		setEnv   bool
		setFlag  bool
		wantHost string
	}{
		{name: "파일 값만 있으면 파일 값 사용", wantHost: fileHost},
		{name: "환경변수가 파일 값을 덮어씀", setEnv: true, wantHost: envHost},
		{name: "플래그가 환경변수·파일 값을 모두 덮어씀", setEnv: true, setFlag: true, wantHost: flagHost},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfigFile(t, "default:\n  host: \""+fileHost+"\"\n")

			if tt.setEnv {
				t.Setenv("GITLAB_CLI_HOST", envHost)
			}

			flags := newTestFlags(t)
			_ = flags.Set("config", path)
			if tt.setFlag {
				_ = flags.Set("host", flagHost)
			}

			cfg, err := Load(flags)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.Default.Host != tt.wantHost {
				t.Errorf("Default.Host = %q, want %q", cfg.Default.Host, tt.wantHost)
			}
		})
	}
}

func TestLoad_OutputFormatFlags(t *testing.T) {
	tests := []struct {
		name       string
		flag       string
		wantFormat string
	}{
		{name: "--json이 config의 yaml 설정을 덮어씀", flag: "json", wantFormat: "json"},
		{name: "--yaml이 config의 yaml 설정을 덮어씀", flag: "yaml", wantFormat: "yaml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfigFile(t, "output:\n  format: \"yaml\"\n")

			flags := newTestFlags(t)
			_ = flags.Set("config", path)
			_ = flags.Set(tt.flag, "true")

			cfg, err := Load(flags)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.Output.Format != tt.wantFormat {
				t.Errorf("Output.Format = %q, want %q", cfg.Output.Format, tt.wantFormat)
			}
		})
	}
}

func TestLoad_AgentFlagForcesJSONOutput(t *testing.T) {
	flags := newTestFlags(t)
	_ = flags.Set("config", filepath.Join(t.TempDir(), "missing.yaml"))
	_ = flags.Set("agent", "true")

	cfg, err := Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.Agent.Enabled {
		t.Errorf("Agent.Enabled = false, want true")
	}
	if cfg.Output.Format != "json" {
		t.Errorf("Output.Format = %q, want json (agent forces agent.output_format)", cfg.Output.Format)
	}
}
