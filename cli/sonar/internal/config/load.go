// @author Seok Kyun. Choi.
// @since 2026-10-10
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정
// 파일(--config 포함)을 읽지 않고 이 값을 쓰며, 설정을 파일로 저장하는 길은
// configsrc.CheckWritable(ConfigDataEnv)로 막는다.
const ConfigDataEnv = "SONAR_CLI_CONFIG_DATA"

// DefaultPath returns the default config file path, ~/.sonar-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".sonar-cli", "config.yaml"), nil
}

// ResolvePath returns the config file path to use: the --config flag value
// when set, otherwise DefaultPath().
func ResolvePath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if path, _ := flags.GetString("config"); path != "" {
			return path, nil
		}
	}
	return DefaultPath()
}

// readFile parses the YAML config at path. A missing file yields an empty File.
func readFile(path string) (*File, error) {
	f := &File{Output: defaultOutput()}
	data, fromEnv, err := configsrc.Read(ConfigDataEnv, path)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return f, nil
	}
	if err := yaml.Unmarshal(data, f); err != nil {
		if fromEnv {
			// 값에는 토큰이 들어 있어 원인 오류(내용 일부를 담을 수 있다)를 붙이지 않는다.
			return nil, fmt.Errorf("%s의 YAML을 해석할 수 없습니다", ConfigDataEnv)
		}
		return nil, fmt.Errorf("설정을 해석할 수 없습니다 (%s): %w", path, err)
	}
	return f, nil
}

// Load resolves the configuration by merging, in priority order, CLI flags,
// SONAR_CLI_* environment variables, and the selected profile of the YAML
// config file. The profile is chosen by --profile, then SONAR_CLI_PROFILE,
// then "default".
func Load(flags *pflag.FlagSet) (*Config, error) {
	path, err := ResolvePath(flags)
	if err != nil {
		return nil, err
	}
	f, err := readFile(path)
	if err != nil {
		return nil, err
	}

	name := flagString(flags, "profile")
	if name == "" {
		name = os.Getenv("SONAR_CLI_PROFILE")
	}
	if name == "" {
		name = DefaultProfile
	}
	p, err := f.profile(name)
	if err != nil {
		return nil, err
	}

	cfg := &Config{ProfileName: name, Profile: p, Output: f.Output, Agent: f.Agent}
	applyEnv(cfg)
	applyFlags(cfg, flags)
	if cfg.Profile.Timeout <= 0 {
		cfg.Profile.Timeout = 30
	}
	return cfg, nil
}

func applyEnv(cfg *Config) {
	set := func(dst *string, env string) {
		if v := os.Getenv(env); v != "" {
			*dst = v
		}
	}
	set(&cfg.Profile.URL, "SONAR_CLI_URL")
	set(&cfg.Profile.Token, "SONAR_CLI_TOKEN")
	set(&cfg.Profile.Type, "SONAR_CLI_TYPE")
	set(&cfg.Profile.Organization, "SONAR_CLI_ORGANIZATION")
	set(&cfg.Output.Format, "SONAR_CLI_OUTPUT")
	if v := os.Getenv("SONAR_CLI_TIMEOUT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Profile.Timeout = n
		}
	}
	if v := os.Getenv("SONAR_CLI_AGENT_MODE"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Agent.Enabled = b
		}
	}
}

func applyFlags(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if v := flagString(flags, "url"); v != "" {
		cfg.Profile.URL = v
	}
	if v := flagString(flags, "type"); v != "" {
		cfg.Profile.Type = v
	}
	if v := flagString(flags, "organization"); v != "" {
		cfg.Profile.Organization = v
	}
	if json, _ := flags.GetBool("json"); json {
		cfg.Output.Format = "json"
	}
	if yml, _ := flags.GetBool("yaml"); yml {
		cfg.Output.Format = "yaml"
	}
	if agent, _ := flags.GetBool("agent"); agent {
		cfg.Agent.Enabled = true
	}
}

func flagString(flags *pflag.FlagSet, name string) string {
	if flags == nil {
		return ""
	}
	v, _ := flags.GetString(name)
	return v
}
