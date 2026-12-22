// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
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
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정 파일
// (--config 포함)을 읽지 않고 이 값을 쓰며, 설정·토큰을 파일에 저장하는 길은 막힌다.
const ConfigDataEnv = "GOOGLE_CLI_CONFIG_DATA"

// DefaultProfile은 프로필을 고르지 않았을 때의 이름이다. 토큰 파일은 token.json,
// 다른 프로필은 token-<이름>.json이다.
const DefaultProfile = "default"

var profileName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// Config는 google-cli 설정이다.
type Config struct {
	Default Default `yaml:"default"`
	Output  Output  `yaml:"output"`
	Agent   Agent   `yaml:"agent"`
	// Profiles는 프로필별 클라이언트·토큰이다(applyProfile).
	Profiles map[string]*Profile `yaml:"profiles"`

	// undeclared·declared는 CheckProfile이 쓰려고 Load가 채운다.
	undeclared bool
	declared   []string
}

// Profile은 profiles 항목 하나의 클라이언트와 토큰이다.
type Profile struct {
	ClientID         string            `yaml:"client_id"`
	ClientSecret     string            `yaml:"client_secret"`
	ClientSecretFile string            `yaml:"client_secret_file"`
	BuiltinClient    bool              `yaml:"builtin_client"`
	RefreshToken     string            `yaml:"refresh_token"`
	Scopes           map[string]string `yaml:"scopes"`
}

// Default는 모든 명령이 쓰는 값이다.
type Default struct {
	// ClientID·ClientSecret은 사용자가 자기 구글 클라우드 프로젝트에 만든 OAuth 클라이언트(데스크톱 앱)다.
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	// ClientSecretFile은 콘솔에서 받은 클라이언트 JSON 경로다. client_id가 없을 때만 읽는다.
	ClientSecretFile string `yaml:"client_secret_file"`
	// BuiltinClient가 켜지면 사용자 클라이언트가 있어도 내장 클라이언트를 쓴다.
	BuiltinClient bool `yaml:"builtin_client"`
	// RefreshToken은 로그인으로 받은 리프레시 토큰이다. 있으면 토큰 파일보다 먼저 쓴다.
	RefreshToken string `yaml:"refresh_token"`
	// Profile은 계정 하나를 가리키는 이름(토큰 파일 이름)이다. 비면 default.
	Profile string `yaml:"profile"`
	// Scopes는 서비스별 동의 수준이다(예: gmail: readonly, drive: file). 비면 전부 write.
	Scopes  map[string]string `yaml:"scopes"`
	Timeout int               `yaml:"timeout"`
}

// Output은 결과 출력 형식이다.
type Output struct {
	Format string `yaml:"format"`
	Color  bool   `yaml:"color"`
}

// Agent가 켜지면 모든 명령이 JSON 봉투로만 출력한다.
type Agent struct {
	Enabled bool `yaml:"enabled"`
}

func defaultConfig() *Config {
	return &Config{Default: Default{Timeout: 30}, Output: Output{Format: "human", Color: true}}
}

// StateDir은 설정·토큰을 두는 디렉터리다: $GOOGLE_CLI_HOME 또는 ~/.google-cli.
func StateDir() (string, error) {
	if d := os.Getenv("GOOGLE_CLI_HOME"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".google-cli"), nil
}

// DefaultPath는 기본 설정 파일 경로다.
func DefaultPath() (string, error) {
	dir, err := StateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

// ResolvePath는 --config 값, 없으면 DefaultPath다.
func ResolvePath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if p, _ := flags.GetString("config"); p != "" {
			return p, nil
		}
	}
	return DefaultPath()
}

// Load는 설정을 합친다 — 우선순위는 플래그 > GOOGLE_CLI_* 환경변수 > 설정 파일
// (GOOGLE_CLI_CONFIG_DATA가 있으면 파일 대신 그 값).
func Load(flags *pflag.FlagSet) (*Config, error) {
	path, err := ResolvePath(flags)
	if err != nil {
		return nil, err
	}
	cfg := defaultConfig()
	data, fromEnv, err := configsrc.Read(ConfigDataEnv, path)
	if err != nil {
		return nil, err
	}
	if data != nil {
		dec := yaml.NewDecoder(bytes.NewReader(data))
		if err := dec.Decode(cfg); err != nil && !errors.Is(err, io.EOF) {
			if fromEnv {
				// 값에는 비밀이 들어 있어 원인 오류(내용 일부를 담을 수 있다)를 붙이지 않는다.
				return nil, fmt.Errorf("%s의 YAML을 해석할 수 없습니다", ConfigDataEnv)
			}
			return nil, fmt.Errorf("설정 파일을 해석할 수 없습니다 (%s): %w", path, err)
		}
	}
	if cfg.Default.Timeout <= 0 {
		cfg.Default.Timeout = 30
	}
	if cfg.Output.Format == "" {
		cfg.Output.Format = "human"
	}
	applyProfile(cfg, selectedProfile(cfg, flags))
	applyEnv(cfg)
	applyFlags(cfg, flags)
	return cfg, nil
}

// selectedProfile은 고른 프로필 이름이다: --profile > GOOGLE_CLI_PROFILE > default.profile > default.
func selectedProfile(c *Config, flags *pflag.FlagSet) string {
	name := c.Default.Profile
	if v := os.Getenv("GOOGLE_CLI_PROFILE"); v != "" {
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

// applyProfile은 고른 profiles 항목을 Default에 합친다(환경변수·플래그는 그 뒤에 덮는다).
// 클라이언트를 적은 항목은 default의 클라이언트·scopes를 물려받지 않는다. 토큰은 물려받지 않는다 —
// default.refresh_token은 프로필 default의 것이고, 항목이 없으면 default.profile에 적힌 이름도 쓴다.
func applyProfile(c *Config, name string) {
	fileProfile := strings.TrimSpace(c.Default.Profile)
	d := &c.Default
	p, ok := c.Profiles[name]
	if !ok {
		if name != DefaultProfile && name != fileProfile {
			d.RefreshToken = ""
			c.undeclared = len(c.Profiles) > 0 && os.Getenv("GOOGLE_CLI_REFRESH_TOKEN") == ""
			c.declared = declaredProfiles(fileProfile, slices.Collect(maps.Keys(c.Profiles)))
		}
		return
	}
	if p == nil {
		p = &Profile{}
	}
	if p.ClientID != "" || p.ClientSecretFile != "" || p.BuiltinClient {
		d.ClientID, d.ClientSecret = p.ClientID, p.ClientSecret
		d.ClientSecretFile, d.BuiltinClient = p.ClientSecretFile, p.BuiltinClient
		d.Scopes = p.Scopes
	} else if len(p.Scopes) > 0 {
		d.Scopes = p.Scopes
	}
	d.RefreshToken = p.RefreshToken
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

func applyEnv(c *Config) {
	set := func(dst *string, env string) {
		if v := os.Getenv(env); v != "" {
			*dst = v
		}
	}
	set(&c.Default.ClientID, "GOOGLE_CLI_CLIENT_ID")
	set(&c.Default.ClientSecret, "GOOGLE_CLI_CLIENT_SECRET")
	set(&c.Default.ClientSecretFile, "GOOGLE_CLI_CLIENT_SECRET_FILE")
	set(&c.Default.RefreshToken, "GOOGLE_CLI_REFRESH_TOKEN")
	set(&c.Default.Profile, "GOOGLE_CLI_PROFILE")
	set(&c.Output.Format, "GOOGLE_CLI_OUTPUT")
	if v := os.Getenv("GOOGLE_CLI_BUILTIN_CLIENT"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			c.Default.BuiltinClient = b
		}
	}
	if v := os.Getenv("GOOGLE_CLI_TIMEOUT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			c.Default.Timeout = n
		}
	}
	if v := os.Getenv("GOOGLE_CLI_AGENT_MODE"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			c.Agent.Enabled = b
		}
	}
}

func applyFlags(c *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if f := flags.Lookup("client-secret-file"); f != nil && f.Value.String() != "" {
		c.Default.ClientSecretFile = f.Value.String()
	}
	if f := flags.Lookup("profile"); f != nil && f.Value.String() != "" {
		c.Default.Profile = f.Value.String()
	}
	if b, _ := flags.GetBool("json"); b {
		c.Output.Format = "json"
	}
	if b, _ := flags.GetBool("yaml"); b {
		c.Output.Format = "yaml"
	}
	if b, _ := flags.GetBool("agent"); b {
		c.Agent.Enabled = true
	}
}

// ResolveProfile은 검증한 프로필 이름이다.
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

// TokenPath는 이 프로필의 토큰 파일 경로다.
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

// Client는 OAuth 클라이언트 값과 그 출처다.
type Client struct {
	ID, Secret string
	// Source는 "config"(설정·환경변수의 client_id), "file:<경로>", "builtin"이다. 없으면 빈 값.
	Source string
}

// SourceBuiltin은 내장 클라이언트의 Client.Source다.
const SourceBuiltin = "builtin"

// ErrNoBuiltin은 내장 클라이언트를 요구했는데 아직 내장 id가 없을 때의 입력 오류다.
var ErrNoBuiltin = errors.New("내장 OAuth 클라이언트가 아직 준비되지 않았습니다 — client_id·client_secret(또는 client_secret_file)으로 로그인하세요")

// OAuthClient는 설정이 고르는 클라이언트다 — builtin_client면 내장, 아니면 사용자 클라이언트,
// 그것도 없으면 내장. 아무것도 없으면 Source가 빈 Client다(오류 아님).
func (c *Config) OAuthClient() (Client, error) {
	if c.Default.BuiltinClient {
		return builtinOAuthClient()
	}
	cl, err := c.userClient()
	if err != nil || cl.Source != "" || BuiltinClientID == "" {
		return cl, err
	}
	return builtinOAuthClient()
}

// TokenClient는 토큰을 발급한 종류의 클라이언트다. 토큰은 발급한 클라이언트에 묶인다.
func (c *Config) TokenClient(issuedByBuiltin bool) (Client, error) {
	if issuedByBuiltin {
		return builtinOAuthClient()
	}
	return c.userClient()
}

func builtinOAuthClient() (Client, error) {
	if BuiltinClientID == "" {
		return Client{}, ErrNoBuiltin
	}
	return Client{ID: BuiltinClientID, Source: SourceBuiltin}, nil
}

// userClient는 사용자 클라이언트다 — client_id가 있으면 그 값, 없으면 client_secret_file
// (비면 <상태 디렉터리>/client_secret.json)의 JSON.
func (c *Config) userClient() (Client, error) {
	if c.Default.ClientID != "" {
		return Client{ID: c.Default.ClientID, Secret: c.Default.ClientSecret, Source: "config"}, nil
	}
	path := strings.TrimSpace(c.Default.ClientSecretFile)
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return Client{}, fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
		}
		path = filepath.Join(home, path[2:])
	}
	if path == "" {
		dir, err := StateDir()
		if err != nil {
			return Client{}, err
		}
		path = filepath.Join(dir, "client_secret.json")
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Client{}, nil
	}
	if err != nil {
		return Client{}, fmt.Errorf("OAuth 클라이언트 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}
	id, secret, err := google.ClientFromJSON(data)
	if err != nil {
		return Client{}, fmt.Errorf("%s: %w", path, err)
	}
	return Client{ID: id, Secret: secret, Source: "file:" + path}, nil
}

// ScopeProfile은 로그인에서 동의를 받을 서비스별 수준이다. only가 있으면 "gmail:readonly,drive"
// 같은 "서비스[:수준]" 목록이 설정을 덮고, 없으면 설정의 scopes, 그것도 없으면 전부 write다.
func (c *Config) ScopeProfile(only []string) (map[google.Service]google.Level, error) {
	p := map[google.Service]google.Level{}
	switch {
	case len(only) > 0:
		for _, item := range only {
			name, lvl, _ := strings.Cut(strings.TrimSpace(item), ":")
			svc, err := google.ParseService(strings.TrimSpace(name))
			if err != nil {
				return nil, err
			}
			l := google.Level(strings.TrimSpace(lvl))
			if l == "" {
				l = c.configuredLevel(svc)
			}
			p[svc] = l
		}
	case len(c.Default.Scopes) > 0:
		for name, lvl := range c.Default.Scopes {
			svc, err := google.ParseService(name)
			if err != nil {
				return nil, fmt.Errorf("default.scopes: %w", err)
			}
			p[svc] = google.Level(lvl)
		}
	default:
		p = google.DefaultProfile()
	}
	if _, err := google.ScopesFor(p); err != nil {
		return nil, err
	}
	return p, nil
}

// LoginProfile은 ScopeProfile에 내장 클라이언트의 제한을 더한 것이다. 내장 클라이언트는
// BuiltinServices만 동의를 받고, 아무것도 고르지 않았으면 calendar:write가 기본이다 — 지메일·챗은
// --services나 scopes로 고를 때만 동의를 받는다.
func (c *Config) LoginProfile(only []string, builtin bool) (map[google.Service]google.Level, error) {
	if !builtin {
		return c.ScopeProfile(only)
	}
	if len(only) == 0 && len(c.Default.Scopes) == 0 {
		return map[google.Service]google.Level{google.SvcCalendar: google.LevelWrite}, nil
	}
	p, err := c.ScopeProfile(only)
	if err != nil {
		return nil, err
	}
	for svc := range p {
		if !slices.Contains(BuiltinServices, svc) {
			return nil, fmt.Errorf("내장 클라이언트로는 %s에 동의할 수 없습니다(%v만) — 내 OAuth 클라이언트(client_id·client_secret)로 로그인하세요", svc, BuiltinServices)
		}
	}
	return p, nil
}

func (c *Config) configuredLevel(svc google.Service) google.Level {
	if l, ok := c.Default.Scopes[string(svc)]; ok && l != "" {
		return google.Level(l)
	}
	return google.LevelWrite
}
