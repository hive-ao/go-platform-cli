// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"

	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// DefaultProfile is the profile used when none is selected.
const DefaultProfile = "default"

// DefaultRegion is the region config init writes when --region is omitted.
const DefaultRegion = "ap-northeast-2"

// ProfileEnv selects the profile when --profile is not given.
const ProfileEnv = "AWS_RO_CLI_PROFILE"

// Config is the aws-ro-cli configuration, loaded from
// ~/.aws-ro-cli/config.yaml (or the path given via --config). It is the only
// credential source: AWS_* environment variables and ~/.aws are never read.
type Config struct {
	Default  Default             `yaml:"default"`
	Profiles map[string]*Profile `yaml:"profiles"`
}

// Default holds settings shared by every command.
type Default struct {
	// Profile is the profile used when neither --profile nor AWS_RO_CLI_PROFILE is set.
	Profile string `yaml:"profile"`
}

// Profile is one AWS credential set. All three fields are needed to call AWS.
type Profile struct {
	AccessKeyID     string `yaml:"access_key_id"`
	SecretAccessKey string `yaml:"secret_access_key"`
	Region          string `yaml:"region"`
}

// ProfileError reports that the selected profile is missing from the config
// file or has an empty key. It unwraps to awscli.ErrNoCredentials, so it is
// classified as an auth failure (exit code 2).
type ProfileError struct {
	Name  string
	Path  string
	Known []string
}

// Error implements the error interface.
func (e *ProfileError) Error() string {
	return fmt.Sprintf("프로필 %q이 설정 파일(%s)에 없거나 access_key_id·secret_access_key가 비어 있습니다 — 'aws-ro-cli config init --profile %s'로 설정하세요 (등록된 프로필: %v)",
		e.Name, e.Path, e.Name, e.Known)
}

// Unwrap returns awscli.ErrNoCredentials.
func (e *ProfileError) Unwrap() error { return awscli.ErrNoCredentials }

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정
// 파일(--config 포함)을 읽지 않고 이 값을 쓰며, 설정을 파일로 저장하는 길은
// configsrc.CheckWritable(ConfigDataEnv)로 막는다.
const ConfigDataEnv = "AWS_CLI_CONFIG_DATA"

// DefaultPath returns ~/.aws-ro-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".aws-ro-cli", "config.yaml"), nil
}

// ResolvePath returns the --config flag value when set, otherwise DefaultPath().
func ResolvePath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if path, _ := flags.GetString("config"); path != "" {
			return path, nil
		}
	}
	return DefaultPath()
}

// Load reads the config file at path. A missing file yields an empty Config.
func Load(path string) (*Config, error) {
	cfg := &Config{}
	data, fromEnv, err := configsrc.Read(ConfigDataEnv, path)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return cfg, nil
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		if fromEnv {
			// 값에는 키가 들어 있어 원인 오류(내용 일부를 담을 수 있다)를 붙이지 않는다.
			return nil, fmt.Errorf("%s의 YAML을 해석할 수 없습니다", ConfigDataEnv)
		}
		return nil, fmt.Errorf("설정 파일을 해석할 수 없습니다 (%s): %w", path, err)
	}
	return cfg, nil
}

// SelectName picks the profile name: flag, then the AWS_RO_CLI_PROFILE value
// (env), then default.profile, then "default".
func (c *Config) SelectName(flag, env string) string {
	for _, n := range []string{flag, env, c.Default.Profile} {
		if n = strings.TrimSpace(n); n != "" {
			return n
		}
	}
	return DefaultProfile
}

// DefaultName returns default.profile, or "default" when it is empty.
func (c *Config) DefaultName() string { return c.SelectName("", "") }

// Credentials returns the named profile. It fails with *ProfileError when the
// profile is absent or its access key or secret key is empty; the region is
// not checked here (--region may supply it).
func (c *Config) Credentials(name, path string) (Profile, error) {
	p := c.Profiles[name]
	if p == nil || strings.TrimSpace(p.AccessKeyID) == "" || strings.TrimSpace(p.SecretAccessKey) == "" {
		return Profile{}, &ProfileError{Name: name, Path: path, Known: c.Names()}
	}
	return Profile{
		AccessKeyID:     strings.TrimSpace(p.AccessKeyID),
		SecretAccessKey: strings.TrimSpace(p.SecretAccessKey),
		Region:          strings.TrimSpace(p.Region),
	}, nil
}

// Names returns the profile names in sorted order.
func (c *Config) Names() []string {
	names := make([]string, 0, len(c.Profiles))
	for n := range c.Profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
