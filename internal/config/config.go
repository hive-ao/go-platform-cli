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
	Default Default `mapstructure:"default"`
	Output  Output  `mapstructure:"output"`
	Agent   Agent   `mapstructure:"agent"`
}

// Default holds the settings shared by every command.
type Default struct {
	// CredentialsFile is the path of a service account JSON key. Empty means
	// Application Default Credentials. The key content is never stored here.
	CredentialsFile string `mapstructure:"credentials_file"`
	// Property is the GA4 property used when a command gets none
	// ("123456789" or "properties/123456789").
	Property string `mapstructure:"default_property"`
	Timeout  int    `mapstructure:"timeout"`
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
