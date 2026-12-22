// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package config loads m365-cli's settings: flags > M365_CLI_* environment >
// config file (or its content in M365_CLI_CONFIG_DATA).
package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv holds the config file's content (the same YAML). When set,
// the file is not read and nothing is saved to it (pkg/configsrc).
const ConfigDataEnv = "M365_CLI_CONFIG_DATA"

// DefaultProfile names the token file token.json; other profiles use
// token-<name>.json.
const DefaultProfile = "default"

var profileName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// Config is the whole configuration.
type Config struct {
	Default Default `yaml:"default"`
	Auth    Auth    `yaml:"auth"`
	Output  Output  `yaml:"output"`
	Agent   Agent   `yaml:"agent"`

	// FromEnv is true when the content came from ConfigDataEnv.
	FromEnv bool `yaml:"-"`

	// Profiles holds per-profile clients and tokens; see applyProfile.
	Profiles map[string]*Profile `yaml:"profiles"`

	// undeclared and declared are set by Load for CheckProfile.
	undeclared bool
	declared   []string
}

// Profile is the client and token of one entry of the profiles section.
type Profile struct {
	ClientID      string   `yaml:"client_id"`
	ClientSecret  string   `yaml:"client_secret"`
	BuiltinClient bool     `yaml:"builtin_client"`
	RefreshToken  string   `yaml:"refresh_token"`
	Tenant        string   `yaml:"tenant"`
	Scopes        []string `yaml:"scopes"`
}

// Default holds the registered Azure app and shared settings.
type Default struct {
	// ClientID is the Application (client) ID of the Azure app registration.
	ClientID string `yaml:"client_id"`
	// ClientSecret is empty for a public client (the normal case).
	ClientSecret string `yaml:"client_secret"`
	// BuiltinClient selects the built-in client even when client_id is set.
	BuiltinClient bool `yaml:"builtin_client"`
	// Tenant is common (default), organizations, consumers, a tenant id or domain.
	Tenant string `yaml:"tenant"`
	// Scopes overrides the default scope list.
	Scopes  []string `yaml:"scopes"`
	Profile string   `yaml:"profile"`
	Timeout int      `yaml:"timeout"`
}

// Auth seeds the login: a refresh token obtained elsewhere (for example
// stored in a key store). The local token file takes over once the
// token is refreshed — see cliutil.NewClient.
type Auth struct {
	RefreshToken string `yaml:"refresh_token"`
}

// Output selects the rendering.
type Output struct {
	Format string `yaml:"format"`
}

// Agent switches on JSON-only output.
type Agent struct {
	Enabled bool `yaml:"enabled"`
}

// StateDir is $M365_CLI_HOME or ~/.m365-cli: config file and tokens.
func StateDir() (string, error) {
	if d := os.Getenv("M365_CLI_HOME"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".m365-cli"), nil
}

// DefaultPath is <state dir>/config.yaml.
func DefaultPath() (string, error) {
	d, err := StateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.yaml"), nil
}

// ResolvePath is the --config value or DefaultPath.
func ResolvePath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if p, _ := flags.GetString("config"); p != "" {
			return p, nil
		}
	}
	return DefaultPath()
}

// Load merges file/env content, M365_CLI_* variables and flags.
func Load(flags *pflag.FlagSet) (*Config, error) {
	path, err := ResolvePath(flags)
	if err != nil {
		return nil, err
	}
	cfg := &Config{Default: Default{Timeout: 30}, Output: Output{Format: "human"}}
	data, fromEnv, err := configsrc.Read(ConfigDataEnv, path)
	if err != nil {
		return nil, err
	}
	cfg.FromEnv = fromEnv
	if data != nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			if fromEnv {
				return nil, fmt.Errorf("%s의 설정을 해석할 수 없습니다: %w", ConfigDataEnv, errNoValue(err))
			}
			return nil, fmt.Errorf("설정 파일을 해석할 수 없습니다 (%s): %w", path, err)
		}
		cfg.FromEnv = fromEnv
	}
	applyProfile(cfg, selectedProfile(cfg, flags))
	env := func(name string, dst *string) {
		if v := os.Getenv(name); v != "" {
			*dst = v
		}
	}
	env("M365_CLI_CLIENT_ID", &cfg.Default.ClientID)
	env("M365_CLI_CLIENT_SECRET", &cfg.Default.ClientSecret)
	env("M365_CLI_TENANT", &cfg.Default.Tenant)
	env("M365_CLI_PROFILE", &cfg.Default.Profile)
	env("M365_CLI_REFRESH_TOKEN", &cfg.Auth.RefreshToken)
	env("M365_CLI_OUTPUT", &cfg.Output.Format)
	if v := os.Getenv("M365_CLI_BUILTIN_CLIENT"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Default.BuiltinClient = b
		}
	}
	if v := os.Getenv("M365_CLI_AGENT_MODE"); v == "1" || strings.EqualFold(v, "true") {
		cfg.Agent.Enabled = true
	}
	if flags != nil {
		for flag, dst := range map[string]*string{"client-id": &cfg.Default.ClientID, "tenant": &cfg.Default.Tenant, "profile": &cfg.Default.Profile} {
			if f := flags.Lookup(flag); f != nil && f.Value.String() != "" {
				*dst = f.Value.String()
			}
		}
		if b, _ := flags.GetBool("json"); b {
			cfg.Output.Format = "json"
		}
		if b, _ := flags.GetBool("yaml"); b {
			cfg.Output.Format = "yaml"
		}
		if b, _ := flags.GetBool("agent"); b {
			cfg.Agent.Enabled = true
		}
	}
	return cfg, nil
}

// selectedProfile is --profile, else M365_CLI_PROFILE, else default.profile,
// else "default".
func selectedProfile(c *Config, flags *pflag.FlagSet) string {
	name := c.Default.Profile
	if v := os.Getenv("M365_CLI_PROFILE"); v != "" {
		name = v
	}
	if flags != nil {
		if f := flags.Lookup("profile"); f != nil && f.Value.String() != "" {
			name = f.Value.String()
		}
	}
	if name = strings.TrimSpace(name); name == "" {
		return DefaultProfile
	}
	return name
}

// applyProfile merges the selected profiles entry into Default and Auth;
// environment variables and flags go on top afterwards. An entry that names a
// client inherits neither the default client nor its tenant and scopes. A token
// is never inherited: auth.refresh_token belongs to the profile "default" and,
// when it has no entry, to the one default.profile names.
func applyProfile(c *Config, name string) {
	fileProfile := strings.TrimSpace(c.Default.Profile)
	d := &c.Default
	p, ok := c.Profiles[name]
	if !ok {
		if name != DefaultProfile && name != fileProfile {
			c.Auth.RefreshToken = ""
			c.undeclared = len(c.Profiles) > 0 && os.Getenv("M365_CLI_REFRESH_TOKEN") == ""
			c.declared = declaredProfiles(fileProfile, slices.Collect(maps.Keys(c.Profiles)))
		}
		return
	}
	if p == nil {
		p = &Profile{}
	}
	if p.ClientID != "" || p.BuiltinClient {
		d.ClientID, d.ClientSecret, d.BuiltinClient = p.ClientID, p.ClientSecret, p.BuiltinClient
		d.Tenant, d.Scopes = p.Tenant, p.Scopes
	} else {
		if p.Tenant != "" {
			d.Tenant = p.Tenant
		}
		if len(p.Scopes) > 0 {
			d.Scopes = p.Scopes
		}
	}
	c.Auth.RefreshToken = p.RefreshToken
}

// CheckProfile fails when the config has a profiles section and the selected
// profile is declared nowhere: no entry, not default or default.profile, no
// token in the environment and no token file. Commands that need a token call
// it before any request.
func (c *Config) CheckProfile() error {
	if !c.undeclared {
		return nil
	}
	path, err := c.TokenPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return nil
	}
	name, err := c.ResolveProfile()
	if err != nil {
		return err
	}
	return fmt.Errorf("프로필 %q이(가) 없습니다 — 설정에 있는 프로필: %s (새로 만들려면 auth login --profile %s)", name, strings.Join(c.declared, ", "), name)
}

// declaredProfiles lists the names the config knows, sorted.
func declaredProfiles(fileProfile string, entries []string) []string {
	names := append([]string{DefaultProfile}, entries...)
	if fileProfile != "" {
		names = append(names, fileProfile)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// errNoValue drops yaml's quoted source text: the content holds secrets.
func errNoValue(err error) error {
	msg := err.Error()
	if i := strings.Index(msg, "line "); i >= 0 {
		if j := strings.Index(msg[i:], ":"); j > 0 {
			return fmt.Errorf("%s", msg[i:i+j])
		}
	}
	return fmt.Errorf("형식이 올바르지 않습니다")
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

// TokenPath is the token file of the profile.
func (c *Config) TokenPath() (string, error) {
	p, err := c.ResolveProfile()
	if err != nil {
		return "", err
	}
	d, err := StateDir()
	if err != nil {
		return "", err
	}
	if p == DefaultProfile {
		return filepath.Join(d, "token.json"), nil
	}
	return filepath.Join(d, "token-"+p+".json"), nil
}

// SourceBuiltin is Client.Source of the built-in client.
const SourceBuiltin = "builtin"

// ErrNoBuiltin is the input error of asking for the built-in client before it exists.
var ErrNoBuiltin = errors.New("내장 클라이언트가 아직 준비되지 않았습니다 — 내 Azure 앱의 client_id로 로그인하세요")

// Client is an OAuth client and where it came from ("config", "builtin" or "").
type Client struct{ ID, Secret, Source string }

// OAuthClient is the client the configuration selects: the built-in one when
// builtin_client is set, else the user's, else the built-in one. With neither
// the result is the zero Client.
func (c *Config) OAuthClient() (Client, error) {
	if c.Default.BuiltinClient || (c.Default.ClientID == "" && BuiltinClientID != "") {
		return builtinClient()
	}
	return c.userClient(), nil
}

// TokenClient is the client of the kind that issued a token: a token only
// works with the client it was issued to.
func (c *Config) TokenClient(issuedByBuiltin bool) (Client, error) {
	if issuedByBuiltin {
		return builtinClient()
	}
	return c.userClient(), nil
}

func (c *Config) userClient() Client {
	if c.Default.ClientID == "" {
		return Client{}
	}
	return Client{ID: c.Default.ClientID, Secret: c.Default.ClientSecret, Source: "config"}
}

func builtinClient() (Client, error) {
	if BuiltinClientID == "" {
		return Client{}, ErrNoBuiltin
	}
	return Client{ID: BuiltinClientID, Source: SourceBuiltin}, nil
}

// OAuthTenant is the tenant to use, "common" when unset.
func (c *Config) OAuthTenant() string {
	if c.Default.Tenant == "" {
		return "common"
	}
	return c.Default.Tenant
}

// SaveDefault writes client_id/tenant/profile into the config file's default
// section, keeping other keys. It refuses when the config comes from
// M365_CLI_CONFIG_DATA.
func SaveDefault(path, clientID, tenant, profile string) error {
	if err := configsrc.CheckWritable(ConfigDataEnv); err != nil {
		return err
	}
	doc := map[string]any{}
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("기존 설정 파일을 해석할 수 없습니다 (%s)", path)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}
	def, _ := doc["default"].(map[string]any)
	if def == nil {
		def = map[string]any{}
	}
	for k, v := range map[string]string{"client_id": clientID, "tenant": tenant, "profile": profile} {
		if v != "" {
			def[k] = v
		}
	}
	if _, ok := def["timeout"]; !ok {
		def["timeout"] = 30
	}
	doc["default"] = def
	out, err := yaml.Marshal(doc)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("설정 디렉터리를 만들 수 없습니다: %w", err)
	}
	if err := os.WriteFile(path, out, 0o600); err != nil {
		return fmt.Errorf("설정 파일을 저장할 수 없습니다 (%s): %w", path, err)
	}
	return nil
}
