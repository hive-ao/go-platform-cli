// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// DefaultProfile is the profile used when none is given. Its token file is
// token.json; other profiles use token-<name>.json.
const DefaultProfile = "default"

var profileName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// Config is the top-level go-youtube-cli configuration, loaded from
// ~/.youtube-cli/config.yaml (or the path given via --config).
type Config struct {
	Default Default `mapstructure:"default"`
	Output  Output  `mapstructure:"output"`
	Agent   Agent   `mapstructure:"agent"`
	// Profiles holds per-profile clients and tokens; see applyProfile.
	Profiles map[string]*Profile `mapstructure:"profiles"`

	// undeclared and declared are set by Load for CheckProfile.
	undeclared bool
	declared   []string
}

// Default holds the settings shared by every command.
type Default struct {
	// ClientSecretFile is the path of the Google OAuth client (desktop app)
	// JSON. Empty means <state dir>/client_secret.json.
	ClientSecretFile string `mapstructure:"client_secret_file"`
	// ClientID and ClientSecret are the user's own client; they win over the file.
	ClientID     string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
	// RefreshToken, when set, is used instead of the token file.
	RefreshToken string `mapstructure:"refresh_token"`
	// BuiltinClient selects the built-in client over a user client.
	BuiltinClient bool `mapstructure:"builtin_client"`
	// Profile selects the channel (token file); empty means "default".
	Profile string `mapstructure:"profile"`
	Timeout int    `mapstructure:"timeout"`
}

// Output controls how command results are rendered.
type Output struct {
	Format string `mapstructure:"format"`
	Color  bool   `mapstructure:"color"`
}

// Agent controls whether AI 에이전트 모드 is active. When Enabled, every
// command always emits JSON (see cliutil.WriteResult/PrintAgentError).
type Agent struct {
	Enabled bool `mapstructure:"enabled"`
}

func defaultConfig() *Config {
	return &Config{
		Default: Default{Timeout: 30},
		Output:  Output{Format: "human", Color: true},
	}
}

// StateDir returns the directory that holds the config, client secret and
// tokens: $YOUTUBE_CLI_HOME, or ~/.youtube-cli.
func StateDir() (string, error) {
	if d := os.Getenv("YOUTUBE_CLI_HOME"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".youtube-cli"), nil
}

// ResolveProfile returns the validated profile name.
func (c *Config) ResolveProfile() (string, error) {
	p := strings.TrimSpace(c.Default.Profile)
	if p == "" {
		return DefaultProfile, nil
	}
	if !profileName.MatchString(p) {
		return "", fmt.Errorf("프로필 이름 %q은(는) 영문·숫자·-·_ 40자 이내여야 합니다", p)
	}
	return p, nil
}

// ClientSecretPath returns the OAuth client JSON path (a leading ~/ is expanded).
func (c *Config) ClientSecretPath() (string, error) {
	p := strings.TrimSpace(c.Default.ClientSecretFile)
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
		}
		p = filepath.Join(home, p[2:])
	}
	if p != "" {
		return p, nil
	}
	dir, err := StateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "client_secret.json"), nil
}

// TokenPath returns the token file of the configured profile.
func (c *Config) TokenPath() (string, error) {
	profile, err := c.ResolveProfile()
	if err != nil {
		return "", err
	}
	dir, err := StateDir()
	if err != nil {
		return "", err
	}
	if profile == DefaultProfile {
		return filepath.Join(dir, "token.json"), nil
	}
	return filepath.Join(dir, "token-"+profile+".json"), nil
}
