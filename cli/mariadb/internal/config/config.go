// @author Seok Kyun. Choi.
// @since 2026-10-22
package config

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"
)

// Environment variables read by Load. The password has no flag counterpart:
// flags end up in `ps` output and shell history.
const (
	EnvHost     = "MARIADB_HOST"
	EnvPort     = "MARIADB_PORT"
	EnvUser     = "MARIADB_USER"
	EnvPassword = "MARIADB_PASSWORD"
	EnvDatabase = "MARIADB_DATABASE"
)

// Defaults applied when neither a flag nor an environment variable gives a
// value.
const (
	DefaultPort    = 3306
	DefaultTimeout = 30 * time.Second
)

// Config holds the resolved connection values for one invocation.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	Timeout  time.Duration
}

// MissingError reports a required connection value that is empty, or a value
// that cannot be parsed. Message tells the user how to supply it.
type MissingError struct {
	Message string
}

// Error implements the error interface.
func (e *MissingError) Error() string {
	return e.Message
}

// Load resolves the connection values with the priority flag > environment
// variable > config file (selected profile, see file.go) > default, then checks
// that Host and User are set. fs must define the string flags host, user,
// database, the int flag port and the duration flag timeout; it may define the
// string flags config and profile. A flag counts only when it was given on the
// command line. Warnings go to stderr.
func Load(fs *pflag.FlagSet) (*Config, error) {
	return LoadWithWarn(fs, os.Stderr)
}

// LoadWithWarn is Load with an explicit writer for warnings.
func LoadWithWarn(fs *pflag.FlagSet, warn io.Writer) (*Config, error) {
	prof, err := loadProfile(fs, warn)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Host:     stringValue(fs, "host", EnvHost, prof.Host),
		User:     stringValue(fs, "user", EnvUser, prof.User),
		Database: stringValue(fs, "database", EnvDatabase, prof.Database),
		Password: prof.Password,
	}
	if v := os.Getenv(EnvPassword); v != "" {
		cfg.Password = v
	}

	port, err := portValue(fs, prof.Port)
	if err != nil {
		return nil, err
	}
	cfg.Port = port

	timeout, err := timeoutValue(fs, prof.Timeout)
	if err != nil {
		return nil, err
	}
	cfg.Timeout = timeout

	if cfg.Host == "" {
		return nil, &MissingError{Message: "DB 호스트가 없습니다 — --host, " + EnvHost + " 또는 설정 파일의 host로 지정하세요"}
	}
	if cfg.User == "" {
		return nil, &MissingError{Message: "DB 사용자가 없습니다 — --user, " + EnvUser + " 또는 설정 파일의 user로 지정하세요"}
	}
	return cfg, nil
}

// TimeoutSeconds converts Timeout to whole seconds for the SDK, rounding up
// so that a sub-second timeout does not become the SDK's 30s default.
func (c *Config) TimeoutSeconds() int {
	return int((c.Timeout + time.Second - 1) / time.Second)
}

func stringValue(fs *pflag.FlagSet, flag, env, file string) string {
	if f := fs.Lookup(flag); f != nil && f.Changed {
		return f.Value.String()
	}
	if v := os.Getenv(env); v != "" {
		return v
	}
	return file
}

func portValue(fs *pflag.FlagSet, file int) (int, error) {
	if f := fs.Lookup("port"); f != nil && f.Changed {
		return validPort(f.Value.String(), "--port")
	}
	if v := strings.TrimSpace(os.Getenv(EnvPort)); v != "" {
		return validPort(v, EnvPort)
	}
	if file != 0 {
		return validPort(strconv.Itoa(file), "설정 파일의 port")
	}
	return DefaultPort, nil
}

// timeoutValue applies --timeout only when it was given explicitly, so the
// flag's default does not shadow the file's timeout.
func timeoutValue(fs *pflag.FlagSet, fileSeconds int) (time.Duration, error) {
	timeout := DefaultTimeout
	if f := fs.Lookup("timeout"); f != nil && f.Changed {
		d, err := fs.GetDuration("timeout")
		if err != nil {
			return 0, err
		}
		timeout = d
	} else if fileSeconds != 0 {
		timeout = time.Duration(fileSeconds) * time.Second
	}
	if timeout <= 0 {
		return 0, &MissingError{Message: fmt.Sprintf("제한 시간은 0보다 커야 합니다: %s", timeout)}
	}
	return timeout, nil
}

func validPort(v, source string) (int, error) {
	p, err := strconv.Atoi(v)
	if err != nil || p < 1 || p > 65535 {
		return 0, &MissingError{Message: fmt.Sprintf("%s 값이 포트 번호가 아닙니다: %q", source, v)}
	}
	return p, nil
}
