// @author Seok Kyun. Choi.
// @since 2026-11-05
package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sampleFile = `default:
  host: fh
  port: 3310
  user: fu
  password: fpw
  database: fdb
  timeout: 7
  unknown_key: ignored
profiles:
  stage:
    host: sh
    user: su
`

func writeFile(t *testing.T, body string, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFileOnly(t *testing.T) {
	setEnv(t, nil)
	p := writeFile(t, sampleFile, 0o600)
	cfg, err := Load(newFlags(t, "--config", p))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Host: "fh", Port: 3310, User: "fu", Password: "fpw", Database: "fdb", Timeout: 7 * time.Second}
	if *cfg != want {
		t.Errorf("%+v, want %+v", *cfg, want)
	}
}

func TestDefaultPathFile(t *testing.T) {
	setEnv(t, nil)
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".mariadb-cli"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".mariadb-cli", "config.yaml"), []byte(sampleFile), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(newFlags(t))
	if err != nil || cfg.Host != "fh" {
		t.Errorf("cfg=%+v err=%v", cfg, err)
	}
}

func TestEnvAndFlagBeatFile(t *testing.T) {
	setEnv(t, map[string]string{EnvHost: "eh", EnvPassword: "epw"})
	p := writeFile(t, sampleFile, 0o600)
	cfg, err := Load(newFlags(t, "--config", p))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "eh" || cfg.Password != "epw" || cfg.User != "fu" {
		t.Errorf("환경변수: %+v", *cfg)
	}
	cfg, err = Load(newFlags(t, "--config", p, "--host", "xh", "--port", "1", "--timeout", "2s"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "xh" || cfg.Port != 1 || cfg.Timeout != 2*time.Second {
		t.Errorf("플래그: %+v", *cfg)
	}
}

func TestProfileSelection(t *testing.T) {
	setEnv(t, nil)
	p := writeFile(t, sampleFile, 0o600)
	cfg, err := Load(newFlags(t, "--config", p, "--profile", "stage"))
	if err != nil {
		t.Fatal(err)
	}
	// 프로필은 default와 섞이지 않는다.
	want := Config{Host: "sh", Port: 3306, User: "su", Timeout: DefaultTimeout}
	if *cfg != want {
		t.Errorf("%+v, want %+v", *cfg, want)
	}
	t.Setenv(EnvProfile, "stage")
	cfg, err = Load(newFlags(t, "--config", p))
	if err != nil || cfg.Host != "sh" {
		t.Errorf("환경변수 프로필: %+v %v", cfg, err)
	}
	cfg, err = Load(newFlags(t, "--config", p, "--profile", "default"))
	if err != nil || cfg.Host != "fh" {
		t.Errorf("--profile이 환경변수보다 앞: %+v %v", cfg, err)
	}
}

func TestFileErrors(t *testing.T) {
	setEnv(t, map[string]string{EnvHost: "h", EnvUser: "u"})
	good := writeFile(t, sampleFile, 0o600)
	cases := map[string][]string{
		"없는 프로필":         {"--config", good, "--profile", "nope"},
		"깨진 YAML":        {"--config", writeFile(t, "default: [", 0o600)},
		"없는 --config 경로": {"--config", filepath.Join(t.TempDir(), "nope.yaml")},
		"파일의 잘못된 포트":     {"--config", writeFile(t, "default:\n  port: 70000\n", 0o600)},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Load(newFlags(t, args...))
			var missing *MissingError
			if !errors.As(err, &missing) {
				t.Errorf("err = %v, want *MissingError", err)
			}
		})
	}
}

func TestNoDefaultFileBehavesAsBefore(t *testing.T) {
	setEnv(t, map[string]string{EnvHost: "h", EnvUser: "u"})
	cfg, err := Load(newFlags(t))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Host: "h", Port: 3306, User: "u", Timeout: DefaultTimeout}
	if *cfg != want {
		t.Errorf("%+v, want %+v", *cfg, want)
	}
}

func TestFileTimeoutAppliedUnlessFlagGiven(t *testing.T) {
	setEnv(t, nil)
	p := writeFile(t, sampleFile, 0o600)
	cfg, _ := Load(newFlags(t, "--config", p))
	if cfg.Timeout != 7*time.Second {
		t.Errorf("파일 timeout: %s", cfg.Timeout)
	}
	cfg, _ = Load(newFlags(t, "--config", p, "--timeout", "30s"))
	if cfg.Timeout != 30*time.Second {
		t.Errorf("명시한 --timeout이 파일을 이겨야 한다: %s", cfg.Timeout)
	}
}

func TestPermissionWarning(t *testing.T) {
	setEnv(t, nil)
	var buf bytes.Buffer
	if _, err := LoadWithWarn(newFlags(t, "--config", writeFile(t, sampleFile, 0o644)), &buf); err != nil || !strings.Contains(buf.String(), "경고") {
		t.Errorf("0644 경고 없음: %q %v", buf.String(), err)
	}
	buf.Reset()
	if _, err := LoadWithWarn(newFlags(t, "--config", writeFile(t, sampleFile, 0o600)), &buf); err != nil || buf.Len() != 0 {
		t.Errorf("0600은 경고 없어야: %q %v", buf.String(), err)
	}
}
