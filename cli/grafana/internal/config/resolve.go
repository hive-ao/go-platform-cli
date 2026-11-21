// @author Seok Kyun. Choi.
// @since 2026-07-19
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
const ConfigDataEnv = "GRAFANA_CLI_CONFIG_DATA"

// DefaultPath returns the default config file path, ~/.grafana-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".grafana-cli", "config.yaml"), nil
}

// ProfileError reports a selected profile that is not defined in the config
// file. cliutil classifies it as a configuration error (exit code 1, error
// code 400).
type ProfileError struct {
	Name      string
	Available []string
}

func (e *ProfileError) Error() string {
	return fmt.Sprintf("프로필 %q이(가) 설정 파일에 없습니다 (등록된 프로필: %v)", e.Name, e.Available)
}

// readFile reads the YAML config file (a missing file yields defaults),
// binds the non-connection environment variables, and applies the output
// and agent flags. Connection fields are not resolved yet.
func readFile(flags *pflag.FlagSet) (*Config, error) {
	path, err := ResolvePath(flags)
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

	applyOutputFlags(cfg, flags)
	applyAgentFlag(cfg, flags)

	return cfg, nil
}

// Load resolves the configuration by merging, in priority order,
// CLI flags, GRAFANA_CLI_* environment variables, and the YAML config file.
//
// The connection profile is chosen by --profile, GRAFANA_CLI_PROFILE,
// default.profile, then "default". --host/--token and GRAFANA_CLI_HOST/
// GRAFANA_CLI_TOKEN override the selected profile's host/token. An unknown
// profile yields *ProfileError.
func Load(flags *pflag.FlagSet) (*Config, error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, err
	}
	if err := selectProfile(cfg, flags); err != nil {
		return nil, err
	}
	return cfg, nil
}

// LoadGlobal is Load without connection-profile selection: output and agent
// settings resolve even when the selected profile does not exist, so agent
// mode detection still applies to the profile error itself.
func LoadGlobal(flags *pflag.FlagSet) (*Config, error) {
	return readFile(flags)
}

// Profiles returns the profiles defined in the config file in name order,
// plus the name of the one that would be selected. A file without profiles
// yields the single profile "default" (when default.host or default.token is
// set). It does not fail on an unknown --profile.
func Profiles(flags *pflag.FlagSet) (names []string, byName map[string]Profile, active string, err error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, nil, "", err
	}
	return profileNames(cfg), profileMap(cfg), activeName(cfg, flags), nil
}

// profileMap returns the defined profiles, with default.host/token as the
// profile "default" when profiles.default is absent and either is set.
func profileMap(cfg *Config) map[string]Profile {
	byName := map[string]Profile{}
	for n, p := range cfg.Profiles {
		if p != nil {
			byName[n] = *p
		}
	}
	if _, ok := byName[DefaultProfile]; !ok && (cfg.Default.Host != "" || cfg.Default.Token != "") {
		byName[DefaultProfile] = Profile{Host: cfg.Default.Host, Token: cfg.Default.Token}
	}
	return byName
}

func profileNames(cfg *Config) []string {
	names := []string{}
	for n := range profileMap(cfg) {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// SelectedProfile returns the name of the connection profile that Load would
// select (--profile, GRAFANA_CLI_PROFILE, default.profile, then "default"),
// whether or not it is defined in the config file.
func SelectedProfile(flags *pflag.FlagSet) (string, error) {
	cfg, err := readFile(flags)
	if err != nil {
		return "", err
	}
	return activeName(cfg, flags), nil
}

func activeName(cfg *Config, flags *pflag.FlagSet) string {
	if flags != nil {
		if p, _ := flags.GetString("profile"); p != "" {
			return p
		}
	}
	if p := os.Getenv("GRAFANA_CLI_PROFILE"); p != "" {
		return p
	}
	if cfg.Default.Profile != "" {
		return cfg.Default.Profile
	}
	return DefaultProfile
}

// selectProfile fills cfg.Active and cfg.Default.Host/Token from the
// selected profile, then applies the GRAFANA_CLI_HOST/TOKEN env and
// --host/--token flag overrides. Without a profiles entry for "default",
// the default.* values are used unchanged.
func selectProfile(cfg *Config, flags *pflag.FlagSet) error {
	cfg.Active = activeName(cfg, flags)

	if p := cfg.Profiles[cfg.Active]; p != nil {
		cfg.Default.Host, cfg.Default.Token = p.Host, p.Token
	} else if cfg.Active != DefaultProfile {
		return &ProfileError{Name: cfg.Active, Available: profileNames(cfg)}
	}

	if h := os.Getenv("GRAFANA_CLI_HOST"); h != "" {
		cfg.Default.Host = h
	}
	if t := os.Getenv("GRAFANA_CLI_TOKEN"); t != "" {
		cfg.Default.Token = t
	}
	if flags != nil {
		if h, _ := flags.GetString("host"); h != "" {
			cfg.Default.Host = h
		}
		if t, _ := flags.GetString("token"); t != "" {
			cfg.Default.Token = t
		}
	}
	return nil
}

// ResolvePath returns the config file path to use: the --config flag value
// when set, otherwise DefaultPath(). Load uses this, and cli/config's
// `config init` reuses it so both resolve the same file.
func ResolvePath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if path, _ := flags.GetString("config"); path != "" {
			return path, nil
		}
	}
	return DefaultPath()
}

// bindEnv wires the GRAFANA_CLI_* environment variables documented in
// docs/design.md to their config.yaml key. GRAFANA_CLI_HOST/TOKEN are not
// bound: they override the selected profile in selectProfile.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"default.profile": "GRAFANA_CLI_PROFILE",
		"output.format":   "GRAFANA_CLI_OUTPUT",
		"agent.enabled":   "GRAFANA_CLI_AGENT_MODE",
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

// MissingError reports that a setting required to call the Grafana API is
// empty. cliutil classifies it as a configuration error (exit code 1,
// error code 400), not a network error.
type MissingError struct {
	Message string
}

func (e *MissingError) Error() string { return e.Message }

// LoadRequired is Load plus a check that the Grafana host and token are
// set. Every command that calls the Grafana API uses it; detection of agent
// mode and `config init` use Load or ResolvePath so they work without a
// complete configuration.
func LoadRequired(flags *pflag.FlagSet) (*Config, error) {
	cfg, err := Load(flags)
	if err != nil {
		return nil, err
	}
	if err := cfg.Default.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (d Default) validate() error {
	switch {
	case d.Host == "":
		return &MissingError{Message: "Grafana 주소가 설정되어 있지 않습니다 — 'grafana-cli config init', --host 또는 GRAFANA_CLI_HOST로 지정하세요"}
	case d.Token == "":
		return &MissingError{Message: "Grafana 토큰이 설정되어 있지 않습니다 — 'grafana-cli config init', --token 또는 GRAFANA_CLI_TOKEN으로 지정하세요"}
	}
	return nil
}
