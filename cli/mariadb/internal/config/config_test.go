// @author Seok Kyun. Choi.
// @since 2026-10-22
package config

import (
	"errors"
	"testing"
	"time"

	"github.com/spf13/pflag"
)

func newFlags(t *testing.T, args ...string) *pflag.FlagSet {
	t.Helper()
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.String("host", "", "")
	fs.Int("port", DefaultPort, "")
	fs.String("user", "", "")
	fs.String("database", "", "")
	fs.Duration("timeout", DefaultTimeout, "")
	fs.String("config", "", "")
	fs.String("profile", "", "")
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	return fs
}

func setEnv(t *testing.T, kv map[string]string) {
	t.Helper()
	for _, k := range []string{EnvHost, EnvPort, EnvUser, EnvPassword, EnvDatabase} {
		t.Setenv(k, kv[k])
	}
	t.Setenv(EnvProfile, "")
	t.Setenv("HOME", t.TempDir())
}

func TestDefaults(t *testing.T) {
	setEnv(t, map[string]string{EnvHost: "h", EnvUser: "u"})
	cfg, err := Load(newFlags(t))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 3306 || cfg.Timeout != 30*time.Second || cfg.Database != "" || cfg.Password != "" {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestEnvThenFlag(t *testing.T) {
	setEnv(t, map[string]string{EnvHost: "eh", EnvPort: "3307", EnvUser: "eu", EnvPassword: "pw", EnvDatabase: "edb"})

	cfg, err := Load(newFlags(t))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Host: "eh", Port: 3307, User: "eu", Password: "pw", Database: "edb", Timeout: DefaultTimeout}
	if *cfg != want {
		t.Errorf("환경변수: %+v, want %+v", *cfg, want)
	}

	cfg, err = Load(newFlags(t, "--host", "fh", "--port", "3308", "--user", "fu", "--database", "fdb", "--timeout", "5s"))
	if err != nil {
		t.Fatal(err)
	}
	want = Config{Host: "fh", Port: 3308, User: "fu", Password: "pw", Database: "fdb", Timeout: 5 * time.Second}
	if *cfg != want {
		t.Errorf("플래그: %+v, want %+v", *cfg, want)
	}
}

func TestInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		args []string
	}{
		{"호스트 없음", map[string]string{EnvUser: "u"}, nil},
		{"사용자 없음", map[string]string{EnvHost: "h"}, nil},
		{"포트 환경변수 문자", map[string]string{EnvHost: "h", EnvUser: "u", EnvPort: "abc"}, nil},
		{"포트 범위 밖", map[string]string{EnvHost: "h", EnvUser: "u"}, []string{"--port", "70000"}},
		{"timeout 0", map[string]string{EnvHost: "h", EnvUser: "u"}, []string{"--timeout", "0s"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setEnv(t, c.env)
			_, err := Load(newFlags(t, c.args...))
			var missing *MissingError
			if !errors.As(err, &missing) {
				t.Errorf("err = %v, want *MissingError", err)
			}
		})
	}
}

func TestTimeoutSecondsRoundsUp(t *testing.T) {
	for d, want := range map[time.Duration]int{500 * time.Millisecond: 1, 2 * time.Second: 2, 2500 * time.Millisecond: 3} {
		if got := (&Config{Timeout: d}).TimeoutSeconds(); got != want {
			t.Errorf("%s → %d, want %d", d, got, want)
		}
	}
}
