// @author Seok Kyun. Choi.
// @since 2026-10-22
package config

import (
	"fmt"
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
// variable > default, then checks that Host and User are set. fs must define
// the string flags host, user, database, the int flag port and the duration
// flag timeout; a flag counts only when it was given on the command line.
func Load(fs *pflag.FlagSet) (*Config, error) {
	cfg := &Config{
		Host:     stringValue(fs, "host", EnvHost),
		User:     stringValue(fs, "user", EnvUser),
		Database: stringValue(fs, "database", EnvDatabase),
		Password: os.Getenv(EnvPassword),
	}

	port, err := portValue(fs)
	if err != nil {
		return nil, err
	}
	cfg.Port = port

	timeout, err := fs.GetDuration("timeout")
	if err != nil {
		return nil, err
	}
	if timeout <= 0 {
		return nil, &MissingError{Message: fmt.Sprintf("--timeout은 0보다 커야 합니다: %s", timeout)}
	}
	cfg.Timeout = timeout

	if cfg.Host == "" {
		return nil, &MissingError{Message: "DB 호스트가 없습니다 — --host 또는 " + EnvHost + "로 지정하세요"}
	}
	if cfg.User == "" {
		return nil, &MissingError{Message: "DB 사용자가 없습니다 — --user 또는 " + EnvUser + "로 지정하세요"}
	}
	return cfg, nil
}

// TimeoutSeconds converts Timeout to whole seconds for the SDK, rounding up
// so that a sub-second timeout does not become the SDK's 30s default.
func (c *Config) TimeoutSeconds() int {
	return int((c.Timeout + time.Second - 1) / time.Second)
}

func stringValue(fs *pflag.FlagSet, flag, env string) string {
	if f := fs.Lookup(flag); f != nil && f.Changed {
		return f.Value.String()
	}
	return os.Getenv(env)
}

func portValue(fs *pflag.FlagSet) (int, error) {
	if f := fs.Lookup("port"); f != nil && f.Changed {
		return validPort(f.Value.String(), "--port")
	}
	if v := strings.TrimSpace(os.Getenv(EnvPort)); v != "" {
		return validPort(v, EnvPort)
	}
	return DefaultPort, nil
}

func validPort(v, source string) (int, error) {
	p, err := strconv.Atoi(v)
	if err != nil || p < 1 || p > 65535 {
		return 0, &MissingError{Message: fmt.Sprintf("%s 값이 포트 번호가 아닙니다: %q", source, v)}
	}
	return p, nil
}
