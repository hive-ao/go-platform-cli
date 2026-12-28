// @author Seok Kyun. Choi.
// @since 2026-06-24
package config

// Config is the top-level configuration for go-dooray-cli, loaded from
// ~/.config/dooray-cli/config.yaml (or the path given via --config).
type Config struct {
	Dooray   DoorayConfig        `mapstructure:"dooray"`
	Profiles map[string]*Profile `mapstructure:"profiles"`
	// Default holds default.profile, the key the Hive connection screen
	// reads and writes.
	Default DefaultConfig `mapstructure:"default"`
	// Admins holds one Admin API credential per Dooray company (tenant),
	// keyed by the part of the API token before ":". Viper lower-cases map
	// keys, so look entries up with strings.ToLower.
	Admins map[string]*Admin `mapstructure:"admins"`
	// Active is the connection profile selected for this run. After Load,
	// Dooray.Host/Token/Web/AdminHost/AdminToken/FileHost hold that
	// profile's values (after --host/--token and env overrides).
	Active string `mapstructure:"-"`
	// fileDefault is the profile "default" as written under dooray.*, kept
	// before the selected profile overwrites Dooray.
	fileDefault Profile
	Output      OutputConfig `mapstructure:"output"`
	Agent       AgentConfig  `mapstructure:"agent"`
	Cache       CacheConfig  `mapstructure:"cache"`
}

// DefaultProfile is the profile used when none is selected, and the name
// under which a file without a profiles section (only dooray.host/token)
// is read.
const DefaultProfile = "default"

// DefaultConfig selects the connection profile used when neither --profile
// nor DOORAY_CLI_PROFILE is given.
type DefaultConfig struct {
	Profile string `mapstructure:"profile"`
}

// Admin is the Admin API credential shared by every profile of one tenant.
type Admin struct {
	AdminHost  string `mapstructure:"adminHost"`
	AdminToken string `mapstructure:"adminToken"`
}

// Profile is one Dooray connection: every field is bound to one account, so
// a profile never inherits fields from dooray.* (the "default" profile).
type Profile struct {
	Host       string `mapstructure:"host"`
	Token      string `mapstructure:"token"`
	Web        string `mapstructure:"web"`
	AdminHost  string `mapstructure:"adminHost"`
	AdminToken string `mapstructure:"adminToken"`
	FileHost   string `mapstructure:"fileHost"`
}

// DoorayConfig holds Dooray API connection settings. Profile names the
// profile used when --profile and DOORAY_CLI_PROFILE are absent; the
// connection fields in the file are the profile "default".
type DoorayConfig struct {
	Profile  string `mapstructure:"profile"`
	Host     string `mapstructure:"host"`
	Token    string `mapstructure:"token"`
	Web      string `mapstructure:"web"`
	Registry string `mapstructure:"registry"`
	// AdminHost/AdminToken authenticate against Dooray's separate Admin
	// API (org-wide member/organization listing) — a different host and
	// token from Host/Token above. Optional; only member list/get and
	// organization list need them.
	AdminHost  string `mapstructure:"adminHost"`
	AdminToken string `mapstructure:"adminToken"`
	// FileHost overrides the host pkg/dooray derives automatically
	// (https://api. -> https://file-api.) for drive file upload/download/
	// version-update. Optional; only needed on a non-standard deployment
	// (see pkg/dooray/README.md's "드라이브" section).
	FileHost string `mapstructure:"fileHost"`
}

// OutputConfig controls how command results are rendered.
type OutputConfig struct {
	Format string `mapstructure:"format"`
}

// AgentConfig controls whether AI 에이전트 모드 is active. When Enabled,
// every command always emits JSON (see cliutil.WriteResult/PrintAgentError)
// and skips confirmation prompts.
type AgentConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

// CacheConfig controls internal/cache, the ephemeral TTL-bound cache of
// Dooray API lookups (project/wiki ID resolution) — distinct from
// dooray.registry, the permanent registration ledger.
type CacheConfig struct {
	Path       string `mapstructure:"path"`
	TTLMinutes int    `mapstructure:"ttl_minutes"`
}

func defaultConfig() *Config {
	return &Config{
		Output: OutputConfig{Format: "human"},
		Cache:  CacheConfig{TTLMinutes: 1440},
	}
}
