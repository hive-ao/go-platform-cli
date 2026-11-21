// @author Seok Kyun. Choi.
// @since 2026-11-05
package config

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정
// 파일(--config 포함)을 읽지 않고 이 값을 쓴다. 이 CLI에는 설정 쓰기 명령이 없다.
const ConfigDataEnv = "MARIADB_CLI_CONFIG_DATA"

// EnvProfile selects the profile when --profile is not given.
const EnvProfile = "MARIADB_CLI_PROFILE"

// DefaultProfile is the profile used when neither --profile nor EnvProfile is
// set. It is the top-level "default" block of the file.
const DefaultProfile = "default"

// Profile is one connection in the config file. A zero field means "not set":
// the next source (default value) applies. Timeout is in seconds.
type Profile struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	Timeout  int    `yaml:"timeout"`
}

// File is the on-disk layout of ~/.mariadb-cli/config.yaml. Unknown keys are
// ignored. mariadb-cli only reads this file.
type File struct {
	Default  Profile            `yaml:"default"`
	Profiles map[string]Profile `yaml:"profiles,omitempty"`
}

// DefaultPath returns ~/.mariadb-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".mariadb-cli", "config.yaml"), nil
}

// loadProfile reads the config file and returns the selected profile. The
// profile comes from --profile, then EnvProfile, then "default". A missing
// file at the default path yields an empty profile; a missing --config file,
// broken YAML or an unknown profile name is an error. A file readable by group
// or others produces a warning on warn.
func loadProfile(fs *pflag.FlagSet, warn io.Writer) (Profile, error) {
	path, explicit := "", false
	if f := fs.Lookup("config"); f != nil && f.Value.String() != "" {
		path, explicit = f.Value.String(), true
	} else if p, err := DefaultPath(); err == nil {
		path = p
	}

	name := ""
	if f := fs.Lookup("profile"); f != nil {
		name = f.Value.String()
	}
	if name == "" {
		name = os.Getenv(EnvProfile)
	}

	var file File
	if data := os.Getenv(ConfigDataEnv); data != "" {
		if err := yaml.Unmarshal([]byte(data), &file); err != nil {
			// 값에는 비밀번호가 들어 있어 원인 오류(내용 일부를 담을 수 있다)를 붙이지 않는다.
			return Profile{}, &MissingError{Message: ConfigDataEnv + "의 YAML을 해석할 수 없습니다"}
		}
	} else if path != "" {
		data, err := os.ReadFile(path)
		switch {
		case os.IsNotExist(err) && !explicit:
			// No file at the default path is the pre-config-file behavior.
		case err != nil:
			return Profile{}, &MissingError{Message: fmt.Sprintf("설정 파일을 읽을 수 없습니다 (%s): %v", path, err)}
		default:
			if err := yaml.Unmarshal(data, &file); err != nil {
				return Profile{}, &MissingError{Message: fmt.Sprintf("설정 파일을 해석할 수 없습니다 (%s): %v", path, err)}
			}
			if st, err := os.Stat(path); err == nil && st.Mode().Perm()&0o077 != 0 && warn != nil {
				fmt.Fprintf(warn, "경고: 설정 파일 %s의 권한이 %04o입니다 — 비밀번호가 들어 있으니 chmod 600을 권합니다\n", path, st.Mode().Perm())
			}
		}
	}

	if name == "" || name == DefaultProfile {
		return file.Default, nil
	}
	if p, ok := file.Profiles[name]; ok {
		return p, nil
	}
	names := []string{DefaultProfile}
	for n := range file.Profiles {
		names = append(names, n)
	}
	sort.Strings(names[1:])
	return Profile{}, &MissingError{Message: fmt.Sprintf("프로필 %q이(가) 없습니다 — 사용 가능: %s", name, strings.Join(names, ", "))}
}
