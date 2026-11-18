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

func run(t *testing.T, cfgYAML, input string, args ...string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if cfgYAML != "" {
		if err := os.WriteFile(path, []byte(cfgYAML), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range []string{"GITLAB_CLI_HOST", "GITLAB_CLI_TOKEN", "GITLAB_CLI_PROFILE"} {
		t.Setenv(k, "")
	}
	root := &cobra.Command{Use: "gitlab-cli"}
	root.PersistentFlags().String("config", path, "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().String("host", "", "")
	root.PersistentFlags().String("token", "", "")
	root.AddCommand(NewCommand())
	var out, errb bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errb)
	root.SetIn(strings.NewReader(input))
	root.SetArgs(append([]string{"credential"}, args...))
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if errb.Len() != 0 {
		t.Fatalf("stderr: %s", errb.String())
	}
	return out.String()
}

const cfg = `
default:
  profile: a
profiles:
  a:
    host: https://gitlab.a.com
    token: tok-a
  b:
    host: https://gitlab.b.com:8443
    token: tok-b
  c:
    host: https://gitlab.c.com
    token: ""
`

func TestGet(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"active", "protocol=https\nhost=gitlab.a.com\n\n", "username=oauth2\npassword=tok-a\n"},
		{"username kept", "protocol=https\nhost=gitlab.a.com\nusername=me\n\n", "username=me\npassword=tok-a\n"},
		{"port", "protocol=https\nhost=gitlab.b.com:8443\n\n", "username=oauth2\npassword=tok-b\n"},
		{"port mismatch", "protocol=https\nhost=gitlab.b.com\n\n", ""},
		{"unknown host", "protocol=https\nhost=other.com\n\n", ""},
		{"empty token", "protocol=https\nhost=gitlab.c.com\n\n", ""},
		{"http", "protocol=http\nhost=gitlab.a.com\n\n", ""},
		{"eof no blank", "protocol=https\nhost=GITLAB.A.COM", "username=oauth2\npassword=tok-a\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := run(t, cfg, c.in, "get"); got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestNoConfig(t *testing.T) {
	if got := run(t, "", "protocol=https\nhost=gitlab.a.com\n\n", "get"); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestStoreEraseUnknown(t *testing.T) {
	in := "protocol=https\nhost=gitlab.a.com\nusername=x\npassword=y\n\n"
	for _, a := range []string{"store", "erase", "bogus"} {
		if got := run(t, cfg, in, a); got != "" {
			t.Fatalf("%s: got %q", a, got)
		}
	}
}
