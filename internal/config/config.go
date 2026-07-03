// @author Seok Kyun. Choi.
// @since 2026-06-24
package config

// Config is the top-level configuration for go-dooray-cli, loaded from
// ~/.config/dooray-cli/config.yaml (or the path given via --config).
type Config struct {
	Dooray DoorayConfig `mapstructure:"dooray"`
	Output OutputConfig `mapstructure:"output"`
	Agent  AgentConfig  `mapstructure:"agent"`
}

// DoorayConfig holds Dooray API connection settings.
type DoorayConfig struct {
	Host     string `mapstructure:"host"`
	Token    string `mapstructure:"token"`
	Web      string `mapstructure:"web"`
	Registry string `mapstructure:"registry"`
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

func defaultConfig() *Config {
	return &Config{Output: OutputConfig{Format: "human"}}
}
