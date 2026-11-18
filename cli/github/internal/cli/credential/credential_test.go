// @author Seok Kyun. Choi.
// @since 2026-11-19
package credential

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func run(t *testing.T, cfgYAML, stdin string, args ...string) string {
	t.Helper()
	t.Setenv("GITHUB_CLI_TOKEN", "")
	t.Setenv("GITHUB_CLI_PROFILE", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	if cfgYAML != "" {
		if err := os.WriteFile(path, []byte(cfgYAML), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root := &cobra.Command{Use: "github-cli"}
	root.PersistentFlags().String("config", path, "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().String("token", "", "")
	root.AddCommand(NewCommand())
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetIn(strings.NewReader(stdin))
	root.SetArgs(append([]string{"credential"}, args...))
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

const cfg = `
default:
  profile: work
profiles:
  work:
    token: tok-ghe
    host: https://ghe.example.com:8443/api/v3/
  personal:
    token: tok-gh
  empty:
    host: https://empty.example.com
`

func TestGet(t *testing.T) {
	cases := []struct {
		name, cfg, in, want string
	}{
		{"github.com 빈 host 프로필", cfg, "protocol=https\nhost=github.com\n\n", "username=x-access-token\npassword=tok-gh\n"},
		{"GHE 포트 포함", cfg, "protocol=https\nhost=ghe.example.com:8443\n\n", "username=x-access-token\npassword=tok-ghe\n"},
		{"요청 username 유지", cfg, "protocol=https\nhost=github.com\nusername=me\n\n", "username=me\npassword=tok-gh\n"},
		{"EOF 로 끝남·CRLF", cfg, "protocol=https\r\nhost=github.com", "username=x-access-token\npassword=tok-gh\n"},
		{"없는 host", cfg, "protocol=https\nhost=other.example.com\n\n", ""},
		{"포트 다름", cfg, "protocol=https\nhost=ghe.example.com\n\n", ""},
		{"빈 토큰", cfg, "protocol=https\nhost=empty.example.com\n\n", ""},
		{"https 아님", cfg, "protocol=http\nhost=github.com\n\n", ""},
		{"설정 파일 없음", "", "protocol=https\nhost=github.com\n\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := run(t, c.cfg, c.in, "get"); got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestGetActiveProfileWins(t *testing.T) {
	two := "profiles:\n  a:\n    token: tok-a\n  b:\n    token: tok-b\ndefault:\n  profile: b\n"
	if got := run(t, two, "protocol=https\nhost=github.com\n\n", "get"); !strings.Contains(got, "tok-b") {
		t.Fatalf("active profile b expected, got %q", got)
	}
	// 활성 프로필이 안 맞으면 이름 순 첫째.
	mixed := "profiles:\n  a:\n    token: tok-a\n  z:\n    token: tok-z\n    host: https://x.example.com\ndefault:\n  profile: z\n"
	if got := run(t, mixed, "protocol=https\nhost=github.com\n\n", "get"); !strings.Contains(got, "tok-a") {
		t.Fatalf("fallback a expected, got %q", got)
	}
}

func TestGetTokenEnvOverride(t *testing.T) {
	t.Setenv("GITHUB_CLI_TOKEN", "tok-env")
	// run() 이 env 를 비우므로 직접 구성한다.
	path := filepath.Join(t.TempDir(), "c.yaml")
	_ = os.WriteFile(path, []byte("profiles:\n  personal:\n    token: tok-gh\n"), 0o600)
	root := &cobra.Command{Use: "github-cli"}
	root.PersistentFlags().String("config", path, "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().String("token", "", "")
	root.AddCommand(NewCommand())
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetIn(strings.NewReader("protocol=https\nhost=github.com\n\n"))
	root.SetArgs([]string{"credential", "get"})
	_ = root.Execute()
	if !strings.Contains(out.String(), "tok-env") {
		t.Fatalf("got %q", out.String())
	}
}

func TestStoreEraseSilent(t *testing.T) {
	for _, a := range []string{"store", "erase", "bogus"} {
		if got := run(t, cfg, "protocol=https\nhost=github.com\npassword=x\n\n", a); got != "" {
			t.Fatalf("%s printed %q", a, got)
		}
	}
}
