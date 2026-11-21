// @author Seok Kyun. Choi.
// @since 2026-07-12
package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정
// 파일(--config 포함)을 읽지 않고 이 값을 쓰며, 설정을 파일로 저장하는 길은
// configsrc.CheckWritable(ConfigDataEnv)로 막는다.
const ConfigDataEnv = "GITHUB_CLI_CONFIG_DATA"

// DefaultPath returns the default config file path, ~/.github-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".github-cli", "config.yaml"), nil
}

// ProfileError reports a selected profile that is not defined in the config
// file. cliutil maps it to the input-error exit code.
type ProfileError struct {
	Name      string
	Available []string
}

func (e *ProfileError) Error() string {
	return fmt.Sprintf("프로필 %q이(가) 설정 파일에 없습니다 (등록된 프로필: %v)", e.Name, e.Available)
}

// readFile reads the YAML config file (a missing file yields defaults) and
// binds the non-connection environment variables.
func readFile(flags *pflag.FlagSet) (*Config, error) {
	path, err := configPath(flags)
	if err != nil {
		return nil, err
	}

	v := viper.New()
	v.SetConfigType("yaml")

	data, fromEnv, err := configsrc.Read(ConfigDataEnv, path)
	if err != nil {
		return nil, err
	}
	if data != nil {
		if err := v.ReadConfig(bytes.NewReader(data)); err != nil {
			if fromEnv {
				// 값에는 토큰이 들어 있어 원인 오류(내용 일부를 담을 수 있다)를 붙이지 않는다.
				return nil, fmt.Errorf("%s의 YAML을 해석할 수 없습니다", ConfigDataEnv)
			}
			return nil, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
		}
	}

	bindEnv(v)

	cfg := defaultConfig()
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("설정을 해석할 수 없습니다: %w", err)
	}
	return cfg, nil
}

// Load resolves the configuration by merging, in priority order,
// CLI flags, GITHUB_CLI_* environment variables, and the YAML config file.
//
// The connection profile is chosen by --profile, GITHUB_CLI_PROFILE,
// default.profile, then "default". --token and GITHUB_CLI_TOKEN override the
// selected profile's token.
func Load(flags *pflag.FlagSet) (*Config, error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, err
	}

	if err := selectProfile(cfg, flags); err != nil {
		return nil, err
	}

	applyOutputFlags(cfg, flags)
	applyAgentFlag(cfg, flags)

	return cfg, nil
}

// Profiles returns the profiles defined in the config file in name order,
// plus the name of the one that would be selected. A file without profiles
// yields the single profile "default". It does not fail on an unknown
// --profile.
func Profiles(flags *pflag.FlagSet) (names []string, byName map[string]Profile, active string, err error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, nil, "", err
	}
	byName = map[string]Profile{}
	for n, p := range cfg.Profiles {
		if p != nil {
			byName[n] = *p
		}
	}
	if _, ok := byName[DefaultProfile]; !ok && (cfg.Default.Token != "" || cfg.Default.Host != "") {
		byName[DefaultProfile] = Profile{Token: cfg.Default.Token, Host: cfg.Default.Host}
	}
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, byName, activeName(cfg, flags), nil
}

func activeName(cfg *Config, flags *pflag.FlagSet) string {
	if flags != nil {
		if f := flags.Lookup("profile"); f != nil && f.Value.String() != "" {
			return f.Value.String()
		}
	}
	if p := os.Getenv("GITHUB_CLI_PROFILE"); p != "" {
		return p
	}
	if cfg.Default.Profile != "" {
		return cfg.Default.Profile
	}
	return DefaultProfile
}

// selectProfile fills cfg.Active and cfg.Default.Token/Host from the
// selected profile, then applies the GITHUB_CLI_TOKEN env and --token flag
// overrides. Without a profiles entry for "default", the default.* values
// are used unchanged.
func selectProfile(cfg *Config, flags *pflag.FlagSet) error {
	cfg.Active = activeName(cfg, flags)

	if p := cfg.Profiles[cfg.Active]; p != nil {
		cfg.Default.Token, cfg.Default.Host = p.Token, p.Host
	} else if cfg.Active != DefaultProfile {
		names := make([]string, 0, len(cfg.Profiles))
		for n := range cfg.Profiles {
			names = append(names, n)
		}
		sort.Strings(names)
		return &ProfileError{Name: cfg.Active, Available: names}
	}

	if t := os.Getenv("GITHUB_CLI_TOKEN"); t != "" {
		cfg.Default.Token = t
	}
	if flags != nil {
		if f := flags.Lookup("token"); f != nil && f.Value.String() != "" {
			cfg.Default.Token = f.Value.String()
		}
	}
	return nil
}

func configPath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if path, _ := flags.GetString("config"); path != "" {
			return path, nil
		}
	}
	return DefaultPath()
}

// bindEnv wires the GITHUB_CLI_* environment variables documented in
// docs/design.md to their config.yaml key. GITHUB_CLI_TOKEN and
// GITHUB_CLI_PROFILE are not bound: selectProfile applies them.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"output.format": "GITHUB_CLI_OUTPUT",
		"agent.enabled": "GITHUB_CLI_AGENT_MODE",
	}
	for key, env := range envMap {
		_ = v.BindEnv(key, env)
	}
}

// applyOutputFlags applies --json/--yaml, which have no 1:1 config key and
// so cannot be bound through viper.BindPFlag.
func applyOutputFlags(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if json, _ := flags.GetBool("json"); json {
		cfg.Output.Format = "json"
	}
	if yaml, _ := flags.GetBool("yaml"); yaml {
		cfg.Output.Format = "yaml"
	}
}

// applyAgentFlag applies --agent. Once agent mode is enabled,
// cliutil.WriteResult/PrintAgentError always emit JSON regardless of
// cfg.Output.Format, so no forcing happens here.
func applyAgentFlag(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if agent, _ := flags.GetBool("agent"); agent {
		cfg.Agent.Enabled = true
	}
}
