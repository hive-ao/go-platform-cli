// @author Seok Kyun. Choi.
// @since 2026-07-03
package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정
// 파일(--config 포함)을 읽지 않고 이 값을 쓰며, 설정을 파일로 저장하는 길은
// configsrc.CheckWritable(ConfigDataEnv)로 막는다.
const ConfigDataEnv = "DOORAY_CLI_CONFIG_DATA"

// DefaultPath returns the default config file path, ~/.config/dooray-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".config", "dooray-cli", "config.yaml"), nil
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
// CLI flags, DOORAY_CLI_* environment variables, and the YAML config file.
//
// The connection profile is chosen by --profile, DOORAY_CLI_PROFILE,
// default.profile, dooray.profile (old key), then "default". The Admin token
// is admins.<tenant of the token>, else the profile's own adminToken, else
// (single-file config) dooray.adminToken. --host/--token and DOORAY_CLI_HOST/
// DOORAY_CLI_TOKEN override the selected profile's host/token.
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

	if cfg.Dooray.Host == "" {
		return nil, fmt.Errorf("dooray.host는 필수입니다 (config.yaml 또는 --host)")
	}
	if cfg.Dooray.Token == "" {
		return nil, fmt.Errorf("dooray.token은 필수입니다 (config.yaml 또는 --token)")
	}

	return cfg, nil
}

// ProfileInfo is one profile of `config profile list`. Tokens are never
// included.
type ProfileInfo struct {
	Name    string
	Host    string
	Tenant  string // API token's tenant ID, "" when the token has no ":"
	Admin   bool   // an Admin token resolves for this profile
	Default bool
}

// Profiles returns the profiles defined in the config file in name order,
// plus the name of the one that would be selected. A file without profiles
// yields the single profile "default". It does not fail on an unknown
// --profile.
func Profiles(flags *pflag.FlagSet) (infos []ProfileInfo, active string, err error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, "", err
	}
	byName := map[string]Profile{}
	for n, p := range cfg.Profiles {
		if p != nil {
			byName[n] = *p
		}
	}
	if _, ok := byName[DefaultProfile]; !ok && (cfg.Dooray.Host != "" || cfg.Dooray.Token != "") {
		byName[DefaultProfile] = legacyProfile(cfg)
	}
	active = activeName(cfg, flags)
	for n, p := range byName {
		tenant := TenantOf(p.Token)
		_, tok := resolveAdmin(cfg, tenant, p.AdminHost, p.AdminToken)
		infos = append(infos, ProfileInfo{Name: n, Host: p.Host, Tenant: tenant, Admin: tok != "", Default: n == active})
	}
	sort.Slice(infos, func(i, j int) bool { return infos[i].Name < infos[j].Name })
	return infos, active, nil
}

// TenantOf returns the tenant ID of a Dooray token: the trimmed part before
// the first ":". It is "" when the token has no ":".
func TenantOf(token string) string {
	i := strings.Index(token, ":")
	if i < 0 {
		return ""
	}
	return strings.TrimSpace(token[:i])
}

// resolveAdmin picks the Admin credential: admins.<tenant>, else the
// profile's own (host, token) pair.
func resolveAdmin(cfg *Config, tenant, ownHost, ownToken string) (host, token string) {
	if tenant != "" {
		if a := cfg.Admins[strings.ToLower(tenant)]; a != nil && a.AdminToken != "" {
			return a.AdminHost, a.AdminToken
		}
	}
	return ownHost, ownToken
}

func legacyProfile(cfg *Config) Profile {
	d := cfg.Dooray
	return Profile{Host: d.Host, Token: d.Token, Web: d.Web, AdminHost: d.AdminHost, AdminToken: d.AdminToken, FileHost: d.FileHost}
}

// SameTenantWeb returns the web address another profile of the given tenant
// has in the config file (profiles in name order, then dooray.* when the
// file has no "default" profile), or "" when there is none.
func (c *Config) SameTenantWeb(tenant string) string {
	if tenant == "" {
		return ""
	}
	names := make([]string, 0, len(c.Profiles))
	for n := range c.Profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	var candidates []Profile
	for _, n := range names {
		if p := c.Profiles[n]; p != nil {
			candidates = append(candidates, *p)
		}
	}
	if c.Profiles[DefaultProfile] == nil {
		candidates = append(candidates, c.fileDefault)
	}
	for _, p := range candidates {
		if p.Web != "" && strings.EqualFold(TenantOf(p.Token), tenant) {
			return p.Web
		}
	}
	return ""
}

func activeName(cfg *Config, flags *pflag.FlagSet) string {
	if flags != nil {
		if p, _ := flags.GetString("profile"); p != "" {
			return p
		}
	}
	if p := os.Getenv("DOORAY_CLI_PROFILE"); p != "" {
		return p
	}
	if cfg.Default.Profile != "" {
		return cfg.Default.Profile
	}
	if cfg.Dooray.Profile != "" {
		return cfg.Dooray.Profile
	}
	return DefaultProfile
}

// selectProfile fills cfg.Active and the connection fields of cfg.Dooray
// from the selected profile, then applies the DOORAY_CLI_HOST/TOKEN env and
// --host/--token flag overrides. Without a profiles entry for "default",
// the dooray.* values are used unchanged.
func selectProfile(cfg *Config, flags *pflag.FlagSet) error {
	cfg.Active = activeName(cfg, flags)
	cfg.fileDefault = legacyProfile(cfg)

	if p := cfg.Profiles[cfg.Active]; p != nil {
		d := &cfg.Dooray
		d.Host, d.Token, d.Web = p.Host, p.Token, p.Web
		d.AdminHost, d.AdminToken, d.FileHost = p.AdminHost, p.AdminToken, p.FileHost
	} else if cfg.Active != DefaultProfile {
		names := make([]string, 0, len(cfg.Profiles))
		for n := range cfg.Profiles {
			names = append(names, n)
		}
		sort.Strings(names)
		return &ProfileError{Name: cfg.Active, Available: names}
	}

	if h := os.Getenv("DOORAY_CLI_HOST"); h != "" {
		cfg.Dooray.Host = h
	}
	if t := os.Getenv("DOORAY_CLI_TOKEN"); t != "" {
		cfg.Dooray.Token = t
	}
	if flags != nil {
		if h, _ := flags.GetString("host"); h != "" {
			cfg.Dooray.Host = h
		}
		if t, _ := flags.GetString("token"); t != "" {
			cfg.Dooray.Token = t
		}
	}

	// The tenant comes from the final token, so a --token override from
	// another company never picks up this profile's company Admin.
	cfg.Dooray.AdminHost, cfg.Dooray.AdminToken = resolveAdmin(cfg, TenantOf(cfg.Dooray.Token), cfg.Dooray.AdminHost, cfg.Dooray.AdminToken)
	return nil
}

// ResolvePath returns the config file path: --config, else DefaultPath.
func ResolvePath(flags *pflag.FlagSet) (string, error) { return configPath(flags) }

func configPath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if path, _ := flags.GetString("config"); path != "" {
			return path, nil
		}
	}
	return DefaultPath()
}

// bindEnv wires the DOORAY_CLI_* environment variables to their
// config.yaml key. DOORAY_CLI_HOST/TOKEN are not bound: they override the
// selected profile in selectProfile.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"dooray.profile": "DOORAY_CLI_PROFILE",
		"output.format":  "DOORAY_CLI_OUTPUT",
		"agent.enabled":  "DOORAY_CLI_AGENT_MODE",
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

// applyAgentFlag applies --agent.
func applyAgentFlag(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if agent, _ := flags.GetBool("agent"); agent {
		cfg.Agent.Enabled = true
	}
}
