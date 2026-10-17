// @author Seok Kyun. Choi.
// @since 2026-08-23
package config

// Config is the top-level go-kafka-cli configuration, loaded from
// ~/.kafka-cli/config.yaml (or the path given via --config).
type Config struct {
	Default  Default             `mapstructure:"default"`
	Profiles map[string]*Profile `mapstructure:"profiles"`
	// Active is the connection profile selected for this run. After Load,
	// Default.BootstrapServers/ClientID hold that profile's values (after
	// --bootstrap-servers/--client-id and env overrides).
	Active string `mapstructure:"-"`
	Output Output `mapstructure:"output"`
	Agent  Agent  `mapstructure:"agent"`
}

// DefaultProfile is the profile used when none is selected, and the name
// under which a file without a profiles section (only default.*) is read.
const DefaultProfile = "default"

// Profile is one Kafka cluster connection. A profile never inherits fields
// from default.* — an empty client_id stays empty instead of picking up
// another cluster's value.
type Profile struct {
	BootstrapServers []string `mapstructure:"bootstrap_servers"`
	ClientID         string   `mapstructure:"client_id"`
}

// Default holds the Kafka connection settings shared by every command.
// Profile names the profile used when --profile and KAFKA_CLI_PROFILE are
// absent; bootstrap_servers/client_id in this section are the profile
// "default". Timeout applies to every profile.
// There is no tunnel/proxy field here — bootstrap_servers must already be
// reachable; how it becomes reachable (an SSH tunnel already running
// locally, for example) is outside this CLI's scope.
type Default struct {
	Profile          string   `mapstructure:"profile"`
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
