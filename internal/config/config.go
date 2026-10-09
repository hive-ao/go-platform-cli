// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"fmt"
	"sort"
	"strings"
)

// DefaultProfile is the profile used when none is selected.
const DefaultProfile = "default"

// Config is the top-level go-cloudflare-cli configuration, loaded from
// ~/.cloudflare-cli/config.yaml (or the path given via --config).
type Config struct {
	Default  Default             `mapstructure:"default"`
	Profiles map[string]*Profile `mapstructure:"profiles"`
	Output   Output              `mapstructure:"output"`
	Agent    Agent               `mapstructure:"agent"`

	// Active is the profile name selected for this run (--profile, env, default.profile).
	Active string `mapstructure:"-"`
}

// Default holds the settings shared by every command.
type Default struct {
	// Profile is the profile used when --profile is not given.
	Profile string `mapstructure:"profile"`
	Timeout int    `mapstructure:"timeout"`
}

// Profile is one Cloudflare credential set.
type Profile struct {
	// APIToken is a Cloudflare API token scoped to the minimum permissions.
	APIToken string `mapstructure:"api_token"`
	// AccountID is optional; when empty and the token sees one account, that account is used.
	AccountID string `mapstructure:"account_id"`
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
		Default: Default{Profile: DefaultProfile, Timeout: 30},
		Output:  Output{Format: "human", Color: true, Pager: true},
	}
}

// ActiveProfile returns the selected profile with CLOUDFLARE_CLI_API_TOKEN /
// CLOUDFLARE_CLI_ACCOUNT_ID applied on top. It fails when no API token is
// available.
func (c *Config) ActiveProfile(env func(string) string) (*Profile, error) {
	p := Profile{}
	if sel := c.Profiles[c.Active]; sel != nil {
		p = *sel
	}
	if v := strings.TrimSpace(env("CLOUDFLARE_CLI_API_TOKEN")); v != "" {
		p.APIToken = v
	}
	if v := strings.TrimSpace(env("CLOUDFLARE_CLI_ACCOUNT_ID")); v != "" {
		p.AccountID = v
	}
	if strings.TrimSpace(p.APIToken) == "" {
		names := make([]string, 0, len(c.Profiles))
		for n := range c.Profiles {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("프로필 %q에 api_token이 없습니다 — 'cloudflare-cli config init --profile %s'로 설정하세요 (등록된 프로필: %v)", c.Active, c.Active, names)
	}
	return &p, nil
}
