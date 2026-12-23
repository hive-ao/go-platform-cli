// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"fmt"
	"strings"
)

// Config is the top-level go-ga4-cli configuration, loaded from
// ~/.ga4-cli/config.yaml (or the path given via --config).
type Config struct {
	Default  Default             `mapstructure:"default"`
	Profiles map[string]*Profile `mapstructure:"profiles"`
	// Active is the connection profile selected for this run. After Load,
	// Default.CredentialsFile/Property hold that profile's values (after
	// --credentials-file/--property and env overrides).
	Active string `mapstructure:"-"`
	Output Output `mapstructure:"output"`
	Agent  Agent  `mapstructure:"agent"`
}

// DefaultProfile is the profile used when none is selected, and the name
// under which a file without a profiles section (only default.*) is read.
const DefaultProfile = "default"

// Profile is one GA4 connection (service account and property): every field
// is bound to one account, so a profile never inherits fields from default.*
// (the "default" profile).
type Profile struct {
	CredentialsFile string `mapstructure:"credentials_file"`
	Property        string `mapstructure:"default_property"`
	// RefreshToken is a token of the hive cloud login (auth export) and needs
	// BuiltinClient. It is never serialized.
	RefreshToken  string `mapstructure:"refresh_token" json:"-" yaml:"-"`
	BuiltinClient bool   `mapstructure:"builtin_client" json:"-" yaml:"-"`
}

// Default holds the settings shared by every command. Profile names the
// profile used when --profile and GA4_CLI_PROFILE are absent; the
// connection fields in the file are the profile "default".
type Default struct {
	Profile string `mapstructure:"profile"`
	// CredentialsFile is the path of a service account JSON key. Empty means
	// Application Default Credentials. The key content is never stored here.
	CredentialsFile string `mapstructure:"credentials_file"`
	// Property is the GA4 property used when a command gets none
	// ("123456789" or "properties/123456789").
	Property string `mapstructure:"default_property"`
	// RefreshToken and BuiltinClient are the login token of the profile
	// "default" (see Profile).
	RefreshToken  string `mapstructure:"refresh_token" json:"-" yaml:"-"`
	BuiltinClient bool   `mapstructure:"builtin_client" json:"-" yaml:"-"`
	Timeout       int    `mapstructure:"timeout"`
}

// Output controls how command results are rendered.
type Output struct {
	Format string `mapstructure:"format"`
	Color  bool   `mapstructure:"color"`
	Pager  bool   `mapstructure:"pager"`
}

// Agent controls whether AI 에이전트 모드 is active. When Enabled, every
// command always emits JSON (see cliutil.WriteResult/PrintAgentError).
type Agent struct {
	Enabled bool `mapstructure:"enabled"`
}

func defaultConfig() *Config {
	return &Config{
		Default: Default{Timeout: 30},
		Output:  Output{Format: "human", Color: true, Pager: true},
	}
}

// ResolveProperty returns override when set, otherwise the configured
// default property.
func (c *Config) ResolveProperty(override string) (string, error) {
	if p := strings.TrimSpace(override); p != "" {
		return p, nil
	}
	if p := strings.TrimSpace(c.Default.Property); p != "" {
		return p, nil
	}
	return "", fmt.Errorf("GA4 속성이 지정되지 않았습니다 — --property 또는 default_property(config init)를 설정하세요. 속성을 모르면 'ga4-cli account summaries'로 찾습니다")
}
