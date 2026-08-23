// @author Seok Kyun. Choi.
// @since 2026-08-23
package config

// Config is the top-level go-kafka-cli configuration, loaded from
// ~/.kafka-cli/config.yaml (or the path given via --config).
type Config struct {
	Default Default `mapstructure:"default"`
	Output  Output  `mapstructure:"output"`
	Agent   Agent   `mapstructure:"agent"`
}

// Default holds the Kafka connection settings shared by every command.
// There is no tunnel/proxy field here — bootstrap_servers must already be
// reachable; how it becomes reachable (an SSH tunnel already running
// locally, for example) is outside this CLI's scope.
type Default struct {
	BootstrapServers []string `mapstructure:"bootstrap_servers"`
	ClientID         string   `mapstructure:"client_id"`
	Timeout          int      `mapstructure:"timeout"`
}

// Output controls how command results are rendered.
type Output struct {
	Format     string `mapstructure:"format"`
	Color      bool   `mapstructure:"color"`
	Pager      bool   `mapstructure:"pager"`
	DateFormat string `mapstructure:"date_format"`
}

// Agent controls whether AI 에이전트 모드 is active. When Enabled, every
// command always emits JSON (see cliutil.WriteResult/PrintAgentError) and
// skips confirmation prompts — this is not independently configurable, so
// Agent has no other fields.
type Agent struct {
	Enabled bool `mapstructure:"enabled"`
}

func defaultConfig() *Config {
	return &Config{
		Default: Default{Timeout: 30},
		Output: Output{
			Format:     "human",
			Color:      true,
			Pager:      true,
			DateFormat: "2006-01-02 15:04",
		},
	}
}
