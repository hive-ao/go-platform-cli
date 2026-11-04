// @author Seok Kyun. Choi.
// @since 2026-06-24
package config

// Config is the top-level configuration for go-dooray-cli, loaded from
// ~/.config/dooray-cli/config.yaml (or the path given via --config).
type Config struct {
	Dooray DoorayConfig `mapstructure:"dooray"`
	Output OutputConfig `mapstructure:"output"`
	Agent  AgentConfig  `mapstructure:"agent"`
	Cache  CacheConfig  `mapstructure:"cache"`
}

// DoorayConfig holds Dooray API connection settings.
type DoorayConfig struct {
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
