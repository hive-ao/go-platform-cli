// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/hive-ao/go-platform-cli/cli/docker/internal/runner"
)

// fakeDocker is a docker stand-in: it writes its argv (one per line) to
// $FAKE_ARGV, prints $FAKE_STDOUT / $FAKE_STDERR and exits $FAKE_EXIT.
const fakeDocker = `#!/bin/sh
: > "$FAKE_ARGV"
for a in "$@"; do printf '%s\n' "$a" >> "$FAKE_ARGV"; done
[ -n "$FAKE_STDERR" ] && printf '%s\n' "$FAKE_STDERR" >&2
[ -n "$FAKE_STDOUT" ] && printf '%s' "$FAKE_STDOUT"
exit "${FAKE_EXIT:-0}"
`

type env struct {
	t         *testing.T
	argv      string
	allowFile string
}

// setup installs the fake docker via DOCKER_CLI_DOCKER_BIN and an empty
// allow file (everything closed).
func setup(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "docker")
	if err := os.WriteFile(bin, []byte(fakeDocker), 0o755); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, argv: filepath.Join(dir, "argv"), allowFile: filepath.Join(dir, "allow.yaml")}
	t.Setenv(runner.EnvBin, bin)
	t.Setenv("FAKE_ARGV", e.argv)
	t.Setenv("FAKE_STDOUT", "")
	t.Setenv("FAKE_STDERR", "")
	t.Setenv("FAKE_EXIT", "0")
	t.Cleanup(guard.SetPathForTest(e.allowFile))
	return e
}

func (e *env) allow(ops ...string) {
	e.t.Helper()
	body := "docker-cli:\n"
	for _, op := range ops {
		body += "  - " + op + "\n"
	}
	if err := os.WriteFile(e.allowFile, []byte(body), 0o600); err != nil {
		e.t.Fatal(err)
	}
}

// called returns the argv the fake docker got, or nil when it never ran.
func (e *env) called() []string {
	e.t.Helper()
	raw, err := os.ReadFile(e.argv)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		e.t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
}

func run(args ...string) (stdout, stderr string, code int) {
	var o, e bytes.Buffer
	code = Run(context.Background(), args, strings.NewReader(""), &o, &e)
	return o.String(), e.String(), code
}

type envelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Meta   *struct {
		Total int `json:"total"`
	} `json:"meta"`
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func decodeEnv(t *testing.T, s string) envelope {
	t.Helper()
	var env envelope
	if err := json.Unmarshal([]byte(s), &env); err != nil {
		t.Fatalf("봉투가 JSON이 아니다: %v\n%s", err, s)
	}
	return env
}

func TestArgv(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"ps", []string{"ps", "--all", "--filter", "status=running", "--agent"},
			[]string{"ps", "--all", "--filter=status=running", "--format", "{{json .}}"}},
		{"ps 사람(표도 JSON 줄로)", []string{"ps"}, []string{"ps", "--format", "{{json .}}"}},
		{"images", []string{"images", "nginx", "--agent"}, []string{"images", "--format", "{{json .}}", "nginx"}},
		{"inspect", []string{"inspect", "a", "b", "--type", "container", "--agent"}, []string{"inspect", "--type=container", "a", "b"}},
		{"logs 기본 tail", []string{"logs", "web", "--agent"}, []string{"logs", "--tail=200", "web"}},
		{"logs", []string{"logs", "web", "--tail", "5", "--since", "10m", "--agent"}, []string{"logs", "--tail=5", "--since=10m", "web"}},
		{"stats", []string{"stats", "web", "--agent"}, []string{"stats", "--no-stream", "--format", "{{json .}}", "web"}},
		{"version", []string{"version", "--agent"}, []string{"version", "--format", "{{json .}}"}},
		{"version 사람", []string{"version"}, []string{"version"}},
		{"info", []string{"info", "--json"}, []string{"info", "--format", "{{json .}}"}},
		{"network ls", []string{"network", "ls", "--agent"}, []string{"network", "ls", "--format", "{{json .}}"}},
		{"volume ls", []string{"volume", "ls", "--filter", "dangling=true", "--agent"}, []string{"volume", "ls", "--filter=dangling=true", "--format", "{{json .}}"}},
		{"top", []string{"top", "web", "--agent"}, []string{"top", "web"}},
		{"port", []string{"port", "web", "80/tcp", "--agent"}, []string{"port", "web", "80/tcp"}},
		{"diff", []string{"diff", "web", "--agent"}, []string{"diff", "web"}},
		{"history", []string{"history", "alpine", "--agent"}, []string{"history", "--format", "{{json .}}", "alpine"}},
		{"compose ps", []string{"compose", "-f", "a.yml", "-f", "b.yml", "--project-directory", "/p", "ps", "--agent"},
			[]string{"compose", "--file=a.yml", "--file=b.yml", "--project-directory=/p", "ps", "--format", "json"}},
		{"compose config", []string{"compose", "config", "-p", "x", "--agent"}, []string{"compose", "--project-name=x", "config", "--format", "json"}},
		{"compose config 사람", []string{"compose", "config"}, []string{"compose", "config"}},
		{"start", []string{"start", "a", "b", "--agent"}, []string{"start", "a", "b"}},
		{"stop", []string{"stop", "a", "--agent"}, []string{"stop", "a"}},
		{"restart", []string{"restart", "a", "--agent"}, []string{"restart", "a"}},
		{"pull agent는 quiet", []string{"pull", "alpine:3", "--agent"}, []string{"pull", "--quiet", "alpine:3"}},
		{"pull 사람", []string{"pull", "alpine:3"}, []string{"pull", "alpine:3"}},
		{"build", []string{"build", ".", "-t", "a:1", "-t", "a:latest", "-f", "Dockerfile.x", "--build-arg", "V=1", "--target", "prod", "--no-cache", "--agent"},
			[]string{"build", "--tag=a:1", "--tag=a:latest", "--file=Dockerfile.x", "--build-arg=V=1", "--target=prod", "--no-cache", "--quiet", "."}},
		{"run", []string{"run", "-d", "--name", "web", "-p", "8080:80", "-e", "A=1", "-v", "d:/data", "--rm", "nginx", "--agent"},
			[]string{"run", "--detach", "--name=web", "--rm", "--publish=8080:80", "--env=A=1", "--volume=d:/data", "nginx"}},
		{"run 명령", []string{"run", "--agent", "alpine", "--", "echo", "-n", "hi"}, []string{"run", "alpine", "echo", "-n", "hi"}},
		{"exec", []string{"exec", "--agent", "-e", "A=1", "-w", "/app", "web", "--", "ls", "-la"},
			[]string{"exec", "--env=A=1", "--workdir=/app", "web", "ls", "-la"}},
		{"compose up", []string{"compose", "up", "-d", "web", "--agent"}, []string{"compose", "up", "--detach", "web"}},
		{"compose down", []string{"compose", "down", "--agent"}, []string{"compose", "down"}},
		{"tag", []string{"tag", "a:1", "r/a:1", "--agent"}, []string{"tag", "a:1", "r/a:1"}},
		{"network create", []string{"network", "create", "n1", "--driver", "bridge", "--agent"}, []string{"network", "create", "--driver=bridge", "n1"}},
		{"volume create", []string{"volume", "create", "v1", "--agent"}, []string{"volume", "create", "v1"}},
		{"cp", []string{"cp", "web:/etc/hosts", "./hosts", "--agent"}, []string{"cp", "web:/etc/hosts", "./hosts"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := setup(t)
			t.Setenv("FAKE_STDOUT", "[]") // parses as JSON lines and as one JSON value
			stdout, stderr, code := run(c.args...)
			if code != 0 {
				t.Fatalf("exit %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
			}
			if got := e.called(); !reflect.DeepEqual(got, c.want) {
				t.Errorf("argv\n got %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestUsageNeverRunsDocker(t *testing.T) {
	cases := [][]string{
		{"inspect", "--agent", "--", "--format=x"}, // name that is a docker flag
		{"exec", "--agent", "web", "ls"},           // no "--"
		{"run", "--agent", "alpine", "echo"},       // command without "--"
		{"logs", "--agent", "web", "--tail", "-1"},
		{"ps", "--agent", "extra"},
	}
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			e := setup(t)
			stdout, _, code := run(args...)
			if code != 3 {
				t.Errorf("exit = %d, want 3", code)
			}
			if env := decodeEnv(t, stdout); env.Error.Code != "usage" {
				t.Errorf("code = %q", env.Error.Code)
			}
			if e.called() != nil {
				t.Errorf("docker가 실행됐다: %q", e.called())
			}
		})
	}
}

func TestJSONLines(t *testing.T) {
	e := setup(t)
	t.Setenv("FAKE_STDOUT", `{"ID":"abc","Names":"web","Status":"Up 1 minute"}
{"ID":"def","Names":"db","Status":"Exited (0)"}
`)
	stdout, _, code := run("ps", "--all", "--agent")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stdout)
	}
	env := decodeEnv(t, stdout)
	var rows []map[string]string
	if err := json.Unmarshal(env.Data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1]["Names"] != "db" || env.Meta == nil || env.Meta.Total != 2 {
		t.Errorf("data = %s meta = %+v", env.Data, env.Meta)
	}
	_ = e

	// a person sees a table
	stdout, _, _ = run("ps")
	if !strings.Contains(stdout, "CONTAINER ID") || !strings.Contains(stdout, "web") {
		t.Errorf("표가 아니다:\n%s", stdout)
	}

	// --json without --agent: bare data
	stdout, _, _ = run("ps", "--json")
	if !strings.HasPrefix(strings.TrimSpace(stdout), "[") {
		t.Errorf("--json 출력:\n%s", stdout)
	}

	// broken line → docker error, not a crash
	t.Setenv("FAKE_STDOUT", "WARNING: something\n")
	stdout, _, code = run("ps", "--agent")
	if code != 1 || decodeEnv(t, stdout).Error.Code != "docker" {
		t.Errorf("exit %d: %s", code, stdout)
	}
}

func TestEmptyListIsArray(t *testing.T) {
	setup(t)
	stdout, _, _ := run("volume", "ls", "--agent")
	if env := decodeEnv(t, stdout); string(env.Data) != "[]" || env.Meta != nil {
		t.Errorf("data = %s meta = %+v", env.Data, env.Meta)
	}
}

func TestTextResult(t *testing.T) {
	setup(t)
	t.Setenv("FAKE_STDOUT", "out\n")
	t.Setenv("FAKE_STDERR", "err")
	stdout, _, _ := run("logs", "web", "--agent")
	var data TextResult
	if err := json.Unmarshal(decodeEnv(t, stdout).Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.Stdout != "out\n" || data.Stderr != "err\n" {
		t.Errorf("data = %+v", data)
	}

	// a person gets docker's own streams
	stdout, stderr, _ := run("logs", "web")
	if stdout != "out\n" || stderr != "err\n" {
		t.Errorf("stdout %q stderr %q", stdout, stderr)
	}
}

func TestErrorClassification(t *testing.T) {
	cases := []struct {
		name, stderr, exit, code string
		want                     int
	}{
		{"데몬 꺼짐(29)", "failed to connect to the docker API at unix:///var/run/docker.sock; check if the path is correct and if the daemon is running: dial unix /var/run/docker.sock: connect: no such file or directory", "1", "daemon", 6},
		{"데몬 꺼짐(옛)", "Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?", "1", "daemon", 6},
		{"없는 컨테이너", "Error response from daemon: No such container: web", "1", "not_found", 4},
		{"없는 객체", "error: no such object: web", "1", "not_found", 4},
		{"그 밖", "Error response from daemon: container web is not running", "1", "docker", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setup(t)
			t.Setenv("FAKE_STDERR", c.stderr)
			t.Setenv("FAKE_EXIT", c.exit)
			stdout, _, code := run("top", "web", "--agent")
			env := decodeEnv(t, stdout)
			if code != c.want || env.Error.Code != c.code {
				t.Errorf("exit %d code %q, want %d %q", code, env.Error.Code, c.want, c.code)
			}
			if c.code == "docker" && !strings.Contains(env.Error.Message, "is not running") {
				t.Errorf("stderr 끝이 메시지에 없다: %s", env.Error.Message)
			}
		})
	}

	// human mode: one line on stderr, same exit code
	setup(t)
	t.Setenv("FAKE_STDERR", "Cannot connect to the Docker daemon at unix:///x. Is the docker daemon running?")
	t.Setenv("FAKE_EXIT", "1")
	_, stderr, code := run("ps")
	if code != 6 || !strings.Contains(stderr, "Docker 데몬에 연결할 수 없습니다") {
		t.Errorf("exit %d stderr %q", code, stderr)
	}
}

func TestMissingDockerBinary(t *testing.T) {
	setup(t)
	stdout, _, code := run("ps", "--agent", "--docker-bin", filepath.Join(t.TempDir(), "nope"))
	env := decodeEnv(t, stdout)
	if code != 1 || env.Error.Code != "docker" || !strings.Contains(env.Error.Message, "docker 실행 파일을 찾을 수 없습니다") {
		t.Errorf("exit %d env %+v", code, env.Error)
	}
}

func TestEnvSecretsNotInErrors(t *testing.T) {
	setup(t)
	t.Setenv("FAKE_STDERR", "boom")
	t.Setenv("FAKE_EXIT", "125")
	stdout, _, _ := run("run", "--agent", "-e", "TOKEN=s3cret", "alpine")
	if strings.Contains(stdout, "s3cret") {
		t.Errorf("오류 메시지에 -e 값이 들어갔다: %s", stdout)
	}
}

// guardedCases are every irreversible command with the op it is allowed by
// and the argv it runs once open.
var guardedCases = []struct {
	args []string
	op   string
	want []string
}{
	{[]string{"rm", "web"}, "rm", []string{"rm", "web"}},
	{[]string{"rm", "-f", "web"}, "rm", []string{"rm", "--force", "web"}},
	{[]string{"rmi", "a:1"}, "rmi", []string{"rmi", "a:1"}},
	{[]string{"kill", "web"}, "kill", []string{"kill", "web"}},
	{[]string{"push", "r/a:1"}, "push", []string{"push", "--quiet", "r/a:1"}},
	{[]string{"system", "prune", "--all", "--volumes"}, "system prune", []string{"system", "prune", "--all", "--volumes", "--force"}},
	{[]string{"image", "prune", "--filter", "until=24h"}, "image prune", []string{"image", "prune", "--filter=until=24h", "--force"}},
	{[]string{"container", "prune"}, "container prune", []string{"container", "prune", "--force"}},
	{[]string{"volume", "prune"}, "volume prune", []string{"volume", "prune", "--force"}},
	{[]string{"network", "prune"}, "network prune", []string{"network", "prune", "--force"}},
	{[]string{"builder", "prune"}, "builder prune", []string{"builder", "prune", "--force"}},
	{[]string{"volume", "rm", "v1"}, "volume rm", []string{"volume", "rm", "v1"}},
	{[]string{"network", "rm", "n1"}, "network rm", []string{"network", "rm", "n1"}},
	{[]string{"compose", "down", "--volumes"}, "compose down --volumes", []string{"compose", "down", "--volumes"}},
	{[]string{"compose", "down", "-v"}, "compose down --volumes", []string{"compose", "down", "--volumes"}},
	{[]string{"compose", "rm", "web"}, "compose rm", []string{"compose", "rm", "--force", "web"}},
}

func TestGuardClosed(t *testing.T) {
	for _, c := range guardedCases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			e := setup(t)
			stdout, _, code := run(append(c.args, "--agent")...)
			env := decodeEnv(t, stdout)
			if code != 2 || env.Error.Code != "not_allowed" {
				t.Fatalf("exit %d code %q", code, env.Error.Code)
			}
			if !strings.Contains(env.Error.Message, `"`+c.op+`"`) || !strings.Contains(env.Error.Message, "allow.yaml") {
				t.Errorf("메시지에 여는 방법이 없다: %s", env.Error.Message)
			}
			if e.called() != nil {
				t.Errorf("막힌 명령인데 docker가 실행됐다: %q", e.called())
			}
		})
	}
}

func TestGuardOpen(t *testing.T) {
	for _, c := range guardedCases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			e := setup(t)
			e.allow(c.op)
			stdout, stderr, code := run(append(c.args, "--agent")...)
			if code != 0 {
				t.Fatalf("exit %d\n%s%s", code, stdout, stderr)
			}
			if got := e.called(); !reflect.DeepEqual(got, c.want) {
				t.Errorf("argv\n got %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestGuardOtherOpDoesNotOpen(t *testing.T) {
	e := setup(t)
	e.allow("compose down", "rmi", "prune")
	for _, args := range [][]string{{"compose", "down", "--volumes"}, {"rm", "web"}, {"system", "prune"}} {
		if _, _, code := run(append(args, "--agent")...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	if e.called() != nil {
		t.Errorf("docker가 실행됐다: %q", e.called())
	}
}

func TestGuardBrokenFileStaysClosed(t *testing.T) {
	e := setup(t)
	if err := os.WriteFile(e.allowFile, []byte("docker-cli: [rm\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, _, code := run("rm", "web", "--agent")
	if code != 2 || decodeEnv(t, stdout).Error.Code != "not_allowed" || e.called() != nil {
		t.Errorf("exit %d: %s", code, stdout)
	}
}

func TestComposeDownWithoutVolumesIsOpen(t *testing.T) {
	e := setup(t) // nothing allowed
	if _, _, code := run("compose", "down", "--agent"); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if got := e.called(); !reflect.DeepEqual(got, []string{"compose", "down"}) {
		t.Errorf("argv %q", got)
	}
}

func TestConfirmPrompt(t *testing.T) {
	e := setup(t)
	e.allow("rm")

	// no answer (empty stdin) → cancelled, docker not run
	var o, er bytes.Buffer
	code := Run(context.Background(), []string{"rm", "web"}, strings.NewReader(""), &o, &er)
	if code != 0 || !strings.Contains(er.String(), "취소했습니다") || e.called() != nil {
		t.Fatalf("exit %d stderr %q called %q", code, er.String(), e.called())
	}

	// y → runs
	o.Reset()
	er.Reset()
	code = Run(context.Background(), []string{"rm", "web"}, strings.NewReader("y\n"), &o, &er)
	if code != 0 || e.called() == nil {
		t.Fatalf("exit %d stderr %q", code, er.String())
	}

	// --yes skips the prompt
	os.Remove(e.argv)
	if _, stderr, code := run("rm", "web", "--yes"); code != 0 || strings.Contains(stderr, "[y/N]") || e.called() == nil {
		t.Errorf("exit %d stderr %q", code, stderr)
	}
}

func TestHelpListsCommands(t *testing.T) {
	stdout, _, code := run("--help")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	for _, name := range []string{"ps", "compose", "system", "rm", "exec", "logs"} {
		if !strings.Contains(stdout, "  "+name+" ") {
			t.Errorf("--help에 %s가 없다", name)
		}
	}
}
