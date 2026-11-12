// @author Seok Kyun. Choi.
// @since 2026-11-12
package passthrough

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

const profile = `default:
  profile: base
profiles:
  base:
    access_key_id: AKIABASE
    secret_access_key: basesecret
    region: ap-northeast-2
`

// env is a sandbox: a fake aws on PATH, a config file, an allow.yaml.
type env struct {
	dir, config string
}

// setup puts a fake aws first on PATH. It records its arguments and
// environment under dir and prints FAKE_AWS_STDOUT (stderr FAKE_AWS_ERR with
// exit FAKE_AWS_EXIT when FAKE_AWS_ERR is set). allow is the allow.yaml body.
func setup(t *testing.T, allow string) env {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$FAKE_AWS_DIR/args\"\nenv > \"$FAKE_AWS_DIR/env\"\n" +
		"printf '%s' \"$FAKE_AWS_STDOUT\"\n" +
		"if [ -n \"$FAKE_AWS_ERR\" ]; then echo \"$FAKE_AWS_ERR\" >&2; exit \"${FAKE_AWS_EXIT:-254}\"; fi\n"
	if err := os.WriteFile(filepath.Join(bin, "aws"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_AWS_DIR", dir)
	t.Setenv("FAKE_AWS_STDOUT", "")
	t.Setenv("FAKE_AWS_ERR", "")
	t.Setenv("AWS_RO_CLI_AGENT_MODE", "")

	cfg := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfg, []byte(profile), 0o600); err != nil {
		t.Fatal(err)
	}
	allowPath := filepath.Join(dir, "allow.yaml")
	if err := os.WriteFile(allowPath, []byte(allow), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(guard.SetPathForTest(allowPath))
	return env{dir: dir, config: cfg}
}

// run runs the passthrough with --config added and returns stdout, stderr.
func (e env) run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	err := Run(context.Background(), append(args, "--config", e.config), IO{Out: &out, Err: &errOut})
	return out.String(), errOut.String(), err
}

func (e env) read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(e.dir, name))
	if err != nil {
		return ""
	}
	return string(b)
}

func (e env) called(t *testing.T) bool { return e.read(t, "args") != "" }

func TestRunForwardsWithProfileKeyOnly(t *testing.T) {
	e := setup(t, "")
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAENV")
	t.Setenv("AWS_PROFILE", "human")
	t.Setenv("AWS_ENDPOINT_URL", "https://evil.example")
	t.Setenv("AWS_CA_BUNDLE", "/tmp/ca")
	t.Setenv("FAKE_AWS_STDOUT", "ok\n")

	stdout, _, err := e.run(t, "ec2", "describe-security-group-rules", "--filters", "Name=group-id,Values=sg-1", "--region", "us-east-1")
	if err != nil {
		t.Fatal(err)
	}
	if stdout != "ok\n" {
		t.Errorf("stdout = %q", stdout)
	}
	args := strings.Split(strings.TrimSpace(e.read(t, "args")), "\n")
	want := []string{"ec2", "describe-security-group-rules", "--filters", "Name=group-id,Values=sg-1"}
	if strings.Join(args, "|") != strings.Join(want, "|") {
		t.Errorf("args = %v, want %v (--region is aws-ro-cli's, not aws's)", args, want)
	}

	childEnv := e.read(t, "env")
	for _, line := range strings.Split(childEnv, "\n") {
		if !strings.HasPrefix(line, "AWS_") {
			continue
		}
		switch line {
		case "AWS_ACCESS_KEY_ID=AKIABASE", "AWS_SECRET_ACCESS_KEY=basesecret", "AWS_REGION=us-east-1",
			"AWS_DEFAULT_REGION=us-east-1", "AWS_CONFIG_FILE=/dev/null", "AWS_SHARED_CREDENTIALS_FILE=/dev/null",
			"AWS_PAGER=", "AWS_EC2_METADATA_DISABLED=true":
		default:
			t.Errorf("unexpected child env %q", line)
		}
	}
	for _, name := range []string{"AWS_ACCESS_KEY_ID=AKIABASE", "AWS_PAGER=", "AWS_REGION=us-east-1"} {
		if !strings.Contains(childEnv, name+"\n") {
			t.Errorf("child env lacks %s", name)
		}
	}
}

func TestRunClosedOperationsDoNotRunAws(t *testing.T) {
	e := setup(t, "")
	for _, tc := range [][]string{
		{"ec2", "authorize-security-group-ingress", "--group-id", "sg-1"},
		{"s3", "rm", "s3://b/k"},
		{"secretsmanager", "get-secret-value", "--secret-id", "x"},
		{"ssm", "get-parameter", "--name", "/a", "--with-decryption"},
		{"ssm", "get-parameters-by-path", "--path", "/a", "--with-decryption=true"},
		{"sts", "assume-role", "--role-arn", "arn"},
		{"s3api", "get-object", "--bucket", "b", "--key", "k"},
		{"ec2", "describe-instances", "--endpoint-url", "https://evil.example"},
		{"ec2", "describe-instances", "--endpoint-url=https://evil.example"},
		{"ec2", "describe-instances", "--no-verify-ssl"},
		{"redshift", "get-cluster-credentials", "--db-user", "u"},
		{"redshift", "get-cluster-credentials-with-iam", "--db-name", "d"},
		{"redshift-serverless", "get-credentials", "--workgroup-name", "w"},
		{"lightsail", "get-instance-access-details", "--instance-name", "i"},
		{"lightsail", "get-relational-database-master-user-password", "--relational-database-name", "d"},
		{"glue", "get-connection", "--name", "c"},
		{"glue", "get-connections"},
		{"lambda", "get-function", "--function-name", "f"},
		{"ec2", "get-password-data", "--instance-id", "i-1"},
		{"apigateway", "get-api-key", "--api-key", "k", "--include-value"},
		{"apigateway", "get-api-keys", "--include-values"},
		{"ec2", "describe-instances", "--cli-input-json", "file://x.json"},
		{"ec2", "describe-instances", "--cli-input-yaml=file://x.yaml"},
		{"ec2", "describe-instances", "--endpoint", "https://evil.example"},
		{"ssm", "get-parameter", "--name", "/a", "--with-decrypt"},
		{"ec2", "describe-instances", "--ca-bundle", "/tmp/ca"},
		{"ec2", "describe-instance-attribute", "--instance-id", "i-1", "--attribute", "userData"},
		{"ec2", "describe-instance-attribute", "--instance-id", "i-1", "--attribute=userData"},
		{"ec2", "describe-instance-attribute", "--instance-id", "i-1", "--attr", "userdata"},
		{"lambda", "get-function-configuration", "--function-name", "f"},
		{"ec2", "describe-launch-template-versions", "--launch-template-id", "lt-1"},
		{"autoscaling", "describe-launch-configurations"},
		{"ec2", "get-launch-template-data", "--instance-id", "i-1"},
		{"ec2", "describe-spot-fleet-requests"},
		{"ec2", "describe-spot-instance-requests"},
		{"ec2", "describe-instance-attribute", "--instance-id", "i-1", "--attribute", "file:///tmp/a"},
		{"ec2", "describe-instance-attribute", "--instance-id", "i-1", "--attribute=HTTPS://x/a"},
	} {
		_, _, err := e.run(t, tc...)
		if err == nil {
			t.Errorf("%v: want error", tc)
			continue
		}
		if code := cliutil.ExitCode(err); code != 7 {
			t.Errorf("%v: exit = %d, want 7 (%v)", tc, code, err)
		}
		if e.called(t) {
			t.Errorf("%v: aws ran", tc)
		}
	}
}

func TestAllowFileOpensWritesButNotExposedValues(t *testing.T) {
	allow := "aws-ro-cli:\n  - ec2 authorize-security-group-ingress\n  - secretsmanager get-secret-value\n  - ssm get-parameter\n"
	e := setup(t, allow)
	if _, _, err := e.run(t, "ec2", "authorize-security-group-ingress", "--group-id", "sg-1"); err != nil {
		t.Fatalf("listed write op: %v", err)
	}
	if !e.called(t) {
		t.Fatal("listed write op did not run aws")
	}
	if err := os.Remove(filepath.Join(e.dir, "args")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range [][]string{
		{"secretsmanager", "get-secret-value", "--secret-id", "x"},
		{"ssm", "get-parameter", "--name", "/a", "--with-decryption"},
	} {
		if _, _, err := e.run(t, tc...); err == nil {
			t.Errorf("%v: allow.yaml must not open it", tc)
		}
	}
	if e.called(t) {
		t.Error("an exposing operation ran aws")
	}
}

func TestMissingAwsBinary(t *testing.T) {
	e := setup(t, "")
	t.Setenv("PATH", t.TempDir())
	_, _, err := e.run(t, "ec2", "describe-instances")
	if err == nil || !strings.Contains(err.Error(), "공식 aws CLI v2") {
		t.Fatalf("err = %v", err)
	}
	if cliutil.ExitCode(err) != 1 {
		t.Errorf("exit = %d", cliutil.ExitCode(err))
	}
}

func TestNoProfileIsAuthError(t *testing.T) {
	e := setup(t, "")
	var out bytes.Buffer
	err := Run(context.Background(), []string{"ec2", "describe-instances", "--config", filepath.Join(e.dir, "none.yaml")}, IO{Out: &out, Err: &out})
	if err == nil || cliutil.ExitCode(err) != 2 {
		t.Fatalf("err = %v", err)
	}
	if e.called(t) {
		t.Error("aws ran without credentials")
	}
}

func TestHumanModeKeepsAwsExitCode(t *testing.T) {
	e := setup(t, "")
	t.Setenv("FAKE_AWS_ERR", "boom")
	t.Setenv("FAKE_AWS_EXIT", "252")
	_, stderr, err := e.run(t, "ec2", "describe-instances")
	if err == nil || cliutil.ExitCode(err) != 252 || err.Error() != "" {
		t.Fatalf("err = %v, exit = %d", err, cliutil.ExitCode(err))
	}
	if !strings.Contains(stderr, "boom") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestAgentModeEnvelope(t *testing.T) {
	e := setup(t, "")
	t.Setenv("FAKE_AWS_STDOUT", `{"SecurityGroupRules": []}`)
	stdout, _, err := e.run(t, "ec2", "describe-security-group-rules", "--agent", "--output", "text")
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Status string
		Data   map[string]any
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, stdout)
	}
	if env.Status != "success" || env.Data["SecurityGroupRules"] == nil {
		t.Errorf("envelope = %s", stdout)
	}
	args := strings.Split(strings.TrimSpace(e.read(t, "args")), "\n")
	if got := strings.Join(args, " "); got != "ec2 describe-security-group-rules --output json" {
		t.Errorf("args = %q (user's --output must be replaced by json)", got)
	}
}

func TestAgentModeErrorCodes(t *testing.T) {
	for _, tc := range []struct {
		stderr string
		code   string
		exit   int
	}{
		{"An error occurred (UnauthorizedOperation) when calling the X operation: denied", "auth", 2},
		{"An error occurred (InvalidGroup.NotFound) when calling the X operation: gone", "not_found", 4},
		{"An error occurred (Throttling) when calling the X operation: slow", "quota", 5},
		{"An error occurred (Weird) when calling the X operation: ?", "error", 1},
	} {
		e := setup(t, "")
		t.Setenv("FAKE_AWS_ERR", "noise\n"+tc.stderr)
		_, _, err := e.run(t, "ec2", "describe-instances", "--agent")
		if err == nil {
			t.Fatalf("%s: want error", tc.code)
		}
		if got := cliutil.ExitCode(err); got != tc.exit {
			t.Errorf("%s: exit = %d", tc.code, got)
		}
		var buf bytes.Buffer
		cliutil.PrintAgentError(&buf, err)
		var env struct {
			Error struct{ Code, Message string }
		}
		if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
			t.Fatal(err)
		}
		if env.Error.Code != tc.code || env.Error.Message != tc.stderr {
			t.Errorf("%s: error = %+v", tc.code, env.Error)
		}
	}
}

func TestMatches(t *testing.T) {
	root := &cobra.Command{Use: "aws-ro-cli"}
	ec2 := &cobra.Command{Use: "ec2"}
	ec2.AddCommand(&cobra.Command{Use: "list", Run: func(*cobra.Command, []string) {}})
	root.AddCommand(ec2, &cobra.Command{Use: "whoami", Run: func(*cobra.Command, []string) {}}, &cobra.Command{Use: "config"})
	for _, tc := range []struct {
		args []string
		want bool
	}{
		{[]string{"ec2", "describe-security-group-rules", "--filters", "x"}, true},
		{[]string{"--profile", "dev", "ec2", "describe-instances"}, true},
		{[]string{"iam", "list-roles"}, true},
		{[]string{"ec2", "list"}, false},
		{[]string{"ec2", "list", "--state", "running"}, false},
		{[]string{"ec2"}, false},
		{[]string{"whoami", "x"}, false},
		{[]string{"config", "profile"}, false},
		{[]string{"help", "ec2"}, false},
		{[]string{"--help"}, false},
		{[]string{"--bogus", "ec2", "describe-instances"}, false},
		{nil, false},
	} {
		if got := Matches(root, tc.args); got != tc.want {
			t.Errorf("Matches(%v) = %v, want %v", tc.args, got, tc.want)
		}
	}
}
