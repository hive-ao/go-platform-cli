// @author Seok Kyun. Choi.
// @since 2026-07-19
package config

// Config is the top-level go-grafana-cli configuration, loaded from
// ~/.grafana-cli/config.yaml (or the path given via --config).
type Config struct {
	Default  Default             `mapstructure:"default"`
	Profiles map[string]*Profile `mapstructure:"profiles"`
	// Active is the connection profile selected for this run. After Load,
	// Default.Host/Token hold that profile's values (after --host/--token
	// and env overrides).
	Active string `mapstructure:"-"`
	Output Output `mapstructure:"output"`
	Agent  Agent  `mapstructure:"agent"`
}

// DefaultProfile is the profile used when none is selected, and the name
// under which a file without a profiles section (only default.host/token)
// is read.
const DefaultProfile = "default"

// Profile is one Grafana connection (instance·organization). Its fields are
// bound to one account, so a profile never inherits fields from default.*.
type Profile struct {
	Host  string `mapstructure:"host"`
	Token string `mapstructure:"token"`
}

// Default holds the Grafana connection settings shared by every command.
// Profile names the profile used when --profile and GRAFANA_CLI_PROFILE are
// absent; Host/Token in the file are the profile "default". Timeout applies
// to every profile.
type Default struct {
	Profile string `mapstructure:"profile"`
	Host    string `mapstructure:"host"`
	Token   string `mapstructure:"token"`
	Timeout int    `mapstructure:"timeout"`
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
