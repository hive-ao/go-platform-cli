// @author Seok Kyun. Choi.
// @since 2026-10-17
package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/passthrough"
)

// plantAWSEnv fills every standard AWS credential source (environment and
// ~/.aws under a fake HOME) so a test fails if any of them is consulted.
func plantAWSEnv(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAENVENVENVENVENV1")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "envsecret")
	t.Setenv("AWS_PROFILE", "planted")
	t.Setenv("AWS_REGION", "us-west-2")
	t.Setenv("AWS_DEFAULT_REGION", "us-west-2")
	t.Setenv("AWS_RO_CLI_PROFILE", "")
	t.Setenv("AWS_RO_CLI_AGENT_MODE", "")
	awsDir := filepath.Join(home, ".aws")
	if err := os.MkdirAll(awsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	creds := "[default]\naws_access_key_id = AKIAFILEFILEFILEFILE\naws_secret_access_key = filesecret\n[planted]\naws_access_key_id = AKIAPLANTEDPLANTED11\naws_secret_access_key = plantedsecret\n"
	if err := os.WriteFile(filepath.Join(awsDir, "credentials"), []byte(creds), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(awsDir, "config"), []byte("[default]\nregion = us-west-2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, args ...string) (stdout string, err error) {
	t.Helper()
	cmd := newRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), err
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const twoProfiles = `default:
  profile: base
profiles:
  base:
    access_key_id: AKIABASE
    secret_access_key: basesecret
    region: ap-northeast-2
  dev:
    access_key_id: AKIADEV
    secret_access_key: devsecret
    region: us-east-1
  default:
    access_key_id: AKIADEFAULT
    secret_access_key: defaultsecret
    region: eu-west-1
  noregion:
    access_key_id: AKIANOREGION
    secret_access_key: noregionsecret
  nokey:
    region: ap-northeast-2
`

func TestNoProfileIgnoresAWSEnvAndExitsAuth(t *testing.T) {
	plantAWSEnv(t)
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"no config file, default profile", []string{"whoami", "--config", filepath.Join(t.TempDir(), "none.yaml")}},
		{"default home path", []string{"whoami"}},
		{"unknown profile", []string{"whoami", "--config", writeConfig(t, twoProfiles), "--profile", "planted"}},
		{"empty key", []string{"whoami", "--config", writeConfig(t, twoProfiles), "--profile", "nokey"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := run(t, append(tc.args, "--agent")...)
			if err == nil {
				t.Fatal("want error, got nil (a standard AWS credential source was used)")
			}
			if code := cliutil.ExitCode(err); code != 2 {
				t.Fatalf("exit = %d, want 2 (%v)", code, err)
			}
			var buf bytes.Buffer
			cliutil.PrintAgentError(&buf, err)
			var env struct {
				Status string `json:"status"`
				Error  struct{ Code, Message string }
			}
			if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
				t.Fatalf("agent error is not JSON: %v\n%s", err, buf.String())
			}
			if env.Status != "error" || env.Error.Code != "auth" || !strings.Contains(env.Error.Message, "aws-ro-cli config init --profile") {
				t.Errorf("envelope = %+v", env)
			}
		})
	}
}

func TestDefaultHomeConfigPath(t *testing.T) {
	plantAWSEnv(t)
	_, err := run(t, "whoami")
	if err == nil || !strings.Contains(err.Error(), filepath.Join(os.Getenv("HOME"), ".aws-ro-cli", "config.yaml")) {
		t.Fatalf("err = %v, want message naming ~/.aws-ro-cli/config.yaml", err)
	}
}

func TestCredentialsSelectionOrder(t *testing.T) {
	plantAWSEnv(t)
	path := writeConfig(t, twoProfiles)
	tests := []struct {
		name       string
		args       []string
		env        string
		wantKey    string
		wantRegion string
	}{
		{"--profile", []string{"--profile", "dev"}, "default", "AKIADEV", "us-east-1"},
		{"AWS_RO_CLI_PROFILE", nil, "dev", "AKIADEV", "us-east-1"},
		{"default.profile", nil, "", "AKIABASE", "ap-northeast-2"},
		{"--region overrides", []string{"--region", "ap-southeast-1"}, "", "AKIABASE", "ap-southeast-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AWS_RO_CLI_PROFILE", tt.env)
			opts, err := credentialsFor(t, append([]string{"--config", path}, tt.args...)...)
			if err != nil {
				t.Fatal(err)
			}
			if opts.AccessKeyID != tt.wantKey || opts.Region != tt.wantRegion {
				t.Errorf("opts = %s/%s, want %s/%s", opts.AccessKeyID, opts.Region, tt.wantKey, tt.wantRegion)
			}
		})
	}

	t.Run("fallback default", func(t *testing.T) {
		noDefault := writeConfig(t, strings.Replace(twoProfiles, "default:\n  profile: base\n", "", 1))
		opts, err := credentialsFor(t, "--config", noDefault)
		if err != nil || opts.AccessKeyID != "AKIADEFAULT" || opts.Region != "eu-west-1" {
			t.Fatalf("opts = %+v, %v", opts, err)
		}
	})

	t.Run("no region exits 3", func(t *testing.T) {
		_, err := credentialsFor(t, "--config", path, "--profile", "noregion")
		if code := cliutil.ExitCode(err); err == nil || code != 3 {
			t.Fatalf("err = %v exit %d, want exit 3", err, code)
		}
	})
}

func credentialsFor(t *testing.T, args ...string) (opts struct{ AccessKeyID, Region string }, err error) {
	t.Helper()
	cmd := newRootCmd()
	fs := cmd.PersistentFlags()
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	o, err := cliutil.Credentials(fs)
	return struct{ AccessKeyID, Region string }{o.AccessKeyID, o.Region}, err
}

func TestConfigInitAndProfileList(t *testing.T) {
	plantAWSEnv(t)
	path := writeConfig(t, "default:\n  profile: base\nprofiles:\n  base:\n    access_key_id: AKIABASE\n    secret_access_key: basesecret\n    region: ap-northeast-2\n")
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_RO_CLI_ACCESS_KEY_ID", "AKIANEW")
	t.Setenv("AWS_RO_CLI_SECRET_ACCESS_KEY", "newsecret")

	if _, err := run(t, "config", "init", "--config", path, "--profile", "dev"); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", st.Mode().Perm())
	}

	out, err := run(t, "config", "profile", "list", "--config", path, "--agent", "--json")
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"AKIA", "secret", "access_key"} {
		if strings.Contains(out, secret) {
			t.Errorf("profile list leaks %q:\n%s", secret, out)
		}
	}
	var env struct {
		Data []struct {
			Name    string `json:"name"`
			Region  string `json:"region"`
			Default bool   `json:"default"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if len(env.Data) != 2 ||
		env.Data[0].Name != "base" || !env.Data[0].Default || env.Data[0].Region != "ap-northeast-2" ||
		env.Data[1].Name != "dev" || env.Data[1].Default || env.Data[1].Region != "ap-northeast-2" {
		t.Errorf("profiles = %+v", env.Data)
	}

	opts, err := credentialsFor(t, "--config", path, "--profile", "dev")
	if err != nil || opts.AccessKeyID != "AKIANEW" {
		t.Errorf("dev = %+v, %v", opts, err)
	}
	opts, err = credentialsFor(t, "--config", path)
	if err != nil || opts.AccessKeyID != "AKIABASE" {
		t.Errorf("default.profile was not preserved: %+v, %v", opts, err)
	}
}

func TestConfigInitWithoutKeysOrTTYFails(t *testing.T) {
	plantAWSEnv(t)
	t.Setenv("AWS_RO_CLI_ACCESS_KEY_ID", "")
	t.Setenv("AWS_RO_CLI_SECRET_ACCESS_KEY", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	cmd := newRootCmd()
	cmd.SetIn(strings.NewReader(""))
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"config", "init", "--config", path})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "AWS_RO_CLI_ACCESS_KEY_ID") {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("config file must not be written")
	}
}

func TestDispatchTypedCommandWinsOverPassthrough(t *testing.T) {
	root := newRootCmd()
	if passthrough.Matches(root, []string{"ec2", "list"}) || passthrough.Matches(root, []string{"s3", "ls", "b"}) ||
		passthrough.Matches(root, []string{"secrets", "get", "x"}) {
		t.Fatal("a typed command must not be forwarded to aws")
	}
	if !passthrough.Matches(root, []string{"ec2", "describe-security-group-rules"}) {
		t.Fatal("an unknown ec2 operation must be forwarded")
	}
}
