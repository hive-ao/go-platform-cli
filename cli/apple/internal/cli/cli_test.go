// @author Seok Kyun. Choi.
// @since 2026-12-10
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

	"github.com/hive-ao/go-platform-cli/cli/apple/internal/osa"
)

// fakeOsascript stands in for osascript: argv after "-l JavaScript -e <src>"
// goes to $FAKE_ARGV (one per line, "-" when none), $FAKE_STDOUT/$FAKE_STDERR
// are printed and the exit code is $FAKE_EXIT. The script source goes to
// $FAKE_SRC so tests can check no user text was spliced into it.
const fakeOsascript = `#!/bin/sh
printf '%s' "$4" > "$FAKE_SRC"
shift 5
: > "$FAKE_ARGV"
for a in "$@"; do printf '%s\n' "$a" >> "$FAKE_ARGV"; done
[ -n "$FAKE_STDERR" ] && printf '%s\n' "$FAKE_STDERR" >&2
[ -n "$FAKE_STDOUT" ] && printf '%s' "$FAKE_STDOUT"
exit "${FAKE_EXIT:-0}"
`

type env struct {
	t         *testing.T
	argv, src string
	allowFile string
	drive     string
}

func setup(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "osascript")
	if err := os.WriteFile(bin, []byte(fakeOsascript), 0o755); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, argv: filepath.Join(dir, "argv"), src: filepath.Join(dir, "src"),
		allowFile: filepath.Join(dir, "allow.yaml"), drive: filepath.Join(dir, "drive")}
	if err := os.MkdirAll(e.drive, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(osa.EnvBin, bin)
	t.Setenv(EnvDriveDir, e.drive)
	t.Setenv("FAKE_ARGV", e.argv)
	t.Setenv("FAKE_SRC", e.src)
	t.Setenv("FAKE_STDOUT", "")
	t.Setenv("FAKE_STDERR", "")
	t.Setenv("FAKE_EXIT", "0")
	t.Cleanup(guard.SetPathForTest(e.allowFile))
	old := newRunner
	newRunner = func() osa.Runner { r := osa.New(); r.Goos = "darwin"; return r }
	t.Cleanup(func() { newRunner = old })
	return e
}

func (e *env) allow(ops ...string) {
	e.t.Helper()
	body := "apple-cli:\n"
	for _, op := range ops {
		body += "  - " + op + "\n"
	}
	if err := os.WriteFile(e.allowFile, []byte(body), 0o600); err != nil {
		e.t.Fatal(err)
	}
}

// called returns the argv the fake got, nil when it never ran.
func (e *env) called() []string {
	e.t.Helper()
	raw, err := os.ReadFile(e.argv)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		e.t.Fatal(err)
	}
	s := strings.TrimSuffix(string(raw), "\n")
	if s == "" {
		return []string{}
	}
	return strings.Split(s, "\n")
}

func run(args ...string) (stdout, stderr string, code int) {
	return runIn("", args...)
}

func runIn(stdin string, args ...string) (stdout, stderr string, code int) {
	var o, e bytes.Buffer
	code = Run(context.Background(), args, strings.NewReader(stdin), &o, &e)
	return o.String(), e.String(), code
}

type envelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Meta   *struct {
		Total int `json:"total"`
	} `json:"meta"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func decodeEnv(t *testing.T, out string) envelope {
	t.Helper()
	var env envelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("봉투가 JSON이 아니다: %v\n%s", err, out)
	}
	return env
}

func TestMailList(t *testing.T) {
	e := setup(t)
	t.Setenv("FAKE_STDOUT", `[{"id":7,"subject":"안녕","sender":"a@b.c","date":"2026-12-10T00:00:00.000Z","read":false},{"id":8,"subject":"x","sender":"d@e.f","date":"2026-12-09T00:00:00.000Z","read":true}]`)
	stdout, _, code := run("mail", "list", "--limit", "5", "--unread", "--agent")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stdout)
	}
	if got, want := e.called(), []string{"", "INBOX", "5", "1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("argv = %q, want %q", got, want)
	}
	env := decodeEnv(t, stdout)
	if env.Status != "success" || env.Meta == nil || env.Meta.Total != 2 {
		t.Errorf("env = %+v", env)
	}

	// a person gets a table
	out, _, _ := run("mail", "list")
	if !strings.Contains(out, "SUBJECT") || !strings.Contains(out, "안녕") {
		t.Errorf("표가 아니다:\n%s", out)
	}
	// --json: bare array
	out, _, _ = run("mail", "list", "--json")
	if !strings.HasPrefix(strings.TrimSpace(out), "[") {
		t.Errorf("--json:\n%s", out)
	}
}

func TestMailListBadLimit(t *testing.T) {
	e := setup(t)
	stdout, _, code := run("mail", "list", "--limit", "0", "--agent")
	if code != 3 || decodeEnv(t, stdout).Error.Code != "usage" || e.called() != nil {
		t.Errorf("exit %d: %s", code, stdout)
	}
}

func TestMailGet(t *testing.T) {
	e := setup(t)
	t.Setenv("FAKE_STDOUT", `{"id":7,"subject":"s","sender":"a@b.c","to":["me@x.y"],"cc":[],"date":"d","read":true,"content":"본문입니다"}`)
	out, _, code := run("mail", "get", "7", "--account", "iCloud", "--mailbox", "Archive")
	if code != 0 || !strings.Contains(out, "본문입니다") || !strings.Contains(out, "Subject: s") {
		t.Errorf("exit %d:\n%s", code, out)
	}
	if got, want := e.called(), []string{"iCloud", "Archive", "7"}; !reflect.DeepEqual(got, want) {
		t.Errorf("argv = %q", got)
	}
	_, _, code = run("mail", "get", "abc")
	if code != 3 {
		t.Errorf("숫자 아닌 id exit %d", code)
	}
}

func TestMailSendClosedByDefault(t *testing.T) {
	e := setup(t)
	stdout, _, code := run("mail", "send", "--to", "a@b.c", "--subject", "s", "--body", "b", "--agent")
	if code != 2 || decodeEnv(t, stdout).Error.Code != "not_allowed" {
		t.Errorf("exit %d: %s", code, stdout)
	}
	if e.called() != nil {
		t.Error("막힌 명령이 osascript를 불렀다")
	}
	if !strings.Contains(stdout, "mail send") {
		t.Errorf("허용 방법을 알리지 않는다: %s", stdout)
	}
}

func TestMailSendAllowed(t *testing.T) {
	e := setup(t)
	e.allow("mail send")
	t.Setenv("FAKE_STDOUT", `{"sent":true,"to":["a@b.c"],"cc":[],"subject":"s\"; evil()"}`)
	stdout, _, code := run("mail", "send", "--to", "a@b.c", "--cc", "c@d.e", "--subject", `s"; evil()`, "--body", "안녕\n'); do()", "--agent")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stdout)
	}
	got := e.called()
	if len(got) < 4 || got[0] != `["a@b.c"]` || got[1] != `["c@d.e"]` || got[2] != `s"; evil()` {
		t.Errorf("argv = %q", got)
	}
	// user text must reach the script only as argv, never inside the source
	src, _ := os.ReadFile(e.src)
	if strings.Contains(string(src), "evil()") {
		t.Error("사용자 글이 스크립트 소스에 섞였다")
	}
}

func TestMailSendBodyFileStdin(t *testing.T) {
	e := setup(t)
	e.allow("mail send")
	t.Setenv("FAKE_STDOUT", `{"sent":true}`)
	_, _, code := runIn("stdin 본문", "mail", "send", "--to", "a@b.c", "--subject", "s", "--body-file", "-", "--yes")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if got := e.called(); len(got) < 4 || got[3] != "stdin 본문" {
		t.Errorf("argv = %q", got)
	}
}

func TestMailSendValidation(t *testing.T) {
	e := setup(t)
	e.allow("mail send")
	for _, args := range [][]string{
		{"mail", "send", "--subject", "s", "--body", "b", "--agent"},
		{"mail", "send", "--to", "not-an-address", "--subject", "s", "--agent"},
		{"mail", "send", "--to", "a@b.c, d@e.f", "--subject", "s", "--agent"},
		{"mail", "send", "--to", "a@b.c", "--agent"},
	} {
		stdout, _, code := run(args...)
		if code != 3 || decodeEnv(t, stdout).Error.Code != "usage" {
			t.Errorf("%v: exit %d: %s", args, code, stdout)
		}
	}
	if e.called() != nil {
		t.Error("검증 실패인데 osascript를 불렀다")
	}
}

func TestMailSendConfirmNo(t *testing.T) {
	e := setup(t)
	e.allow("mail send")
	_, stderr, code := runIn("n\n", "mail", "send", "--to", "a@b.c", "--subject", "s", "--body", "b")
	if code != 0 || !strings.Contains(stderr, "취소") || e.called() != nil {
		t.Errorf("exit %d stderr %q called %v", code, stderr, e.called())
	}
}

func TestNotes(t *testing.T) {
	e := setup(t)
	t.Setenv("FAKE_STDOUT", `[{"id":"x-coredata://1","name":"장보기","folder":"Notes","modified":"2026-12-10T00:00:00.000Z"}]`)
	out, _, code := run("notes", "list", "--folder", "Notes", "--limit", "3")
	if code != 0 || !strings.Contains(out, "장보기") {
		t.Errorf("exit %d:\n%s", code, out)
	}
	if got, want := e.called(), []string{"Notes", "3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("argv = %q", got)
	}

	t.Setenv("FAKE_STDOUT", `{"id":"x-coredata://1","name":"장보기","text":"우유"}`)
	out, _, _ = run("notes", "get", "x-coredata://1")
	if strings.TrimSpace(out) != "우유" {
		t.Errorf("notes get:\n%s", out)
	}

	t.Setenv("FAKE_STDOUT", `{"id":"x-coredata://2","name":"새","folder":"Notes"}`)
	_, _, code = run("notes", "create", "--title", "새", "--body", "<b>x</b>")
	if got := e.called(); code != 0 || !reflect.DeepEqual(got, []string{"", "새", "<b>x</b>"}) {
		t.Errorf("create exit %d argv %q", code, got)
	}
	_, _, code = run("notes", "create", "--body", "x")
	if code != 3 {
		t.Errorf("제목 없이 exit %d", code)
	}

	t.Setenv("FAKE_STDOUT", `{"id":"x","appended":true}`)
	_, _, code = run("notes", "append", "x", "--text", "더")
	if got := e.called(); code != 0 || !reflect.DeepEqual(got, []string{"x", "더"}) {
		t.Errorf("append exit %d argv %q", code, got)
	}
	_, _, code = run("notes", "append", "x")
	if code != 3 {
		t.Errorf("글 없이 exit %d", code)
	}
}

func TestCalendar(t *testing.T) {
	e := setup(t)
	t.Setenv("FAKE_STDOUT", `[{"id":"u1","calendar":"Home","title":"회의","start":"2026-12-11T01:00:00.000Z","end":"2026-12-11T02:00:00.000Z"}]`)
	out, _, code := run("calendar", "events", "list", "--calendar", "Home", "--from", "2026-12-10", "--to", "2026-12-20", "--limit", "9")
	if code != 0 || !strings.Contains(out, "회의") {
		t.Errorf("exit %d:\n%s", code, out)
	}
	got := e.called()
	if len(got) != 4 || got[0] != "Home" || got[3] != "9" || !strings.HasSuffix(got[1], "Z") {
		t.Errorf("argv = %q", got)
	}
	_, _, code = run("calendar", "events", "list", "--from", "2026-12-20", "--to", "2026-12-10")
	if code != 3 {
		t.Errorf("거꾸로 된 기간 exit %d", code)
	}
	_, _, code = run("calendar", "events", "list", "--from", "어제")
	if code != 3 {
		t.Errorf("읽을 수 없는 시각 exit %d", code)
	}

	t.Setenv("FAKE_STDOUT", `{"id":"u2","calendar":"Home","title":"점심","start":"s","end":"e"}`)
	_, _, code = run("calendar", "events", "create", "--calendar", "Home", "--title", "점심", "--start", "2026-12-11T12:00:00+09:00", "--location", "식당")
	got = e.called()
	if code != 0 || len(got) != 7 || got[2] != "2026-12-11T03:00:00Z" || got[3] != "2026-12-11T04:00:00Z" || got[4] != "식당" || got[6] != "0" {
		t.Errorf("create exit %d argv %q", code, got)
	}
	_, _, code = run("calendar", "events", "create", "--title", "x", "--start", "2026-12-11")
	if code != 3 {
		t.Errorf("캘린더 없이 exit %d", code)
	}
	_, _, code = run("calendar", "events", "create", "--calendar", "Home", "--title", "x", "--start", "2026-12-11", "--end", "2026-12-10")
	if code != 3 {
		t.Errorf("끝이 시작보다 앞 exit %d", code)
	}
}

func TestOSAErrorClassification(t *testing.T) {
	cases := []struct {
		stderr string
		code   string
		exit   int
	}{
		{"execution error: Not authorized to send Apple events to Mail. (-1743)", "permission", 5},
		{"execution error: Error: Can't get mailbox \"x\". (-1728)", "not_found", 4},
		{"execution error: Application can't be found. (-10814)", "app", 7},
		{"execution error: something else (-2700)", "osascript", 1},
	}
	for _, c := range cases {
		setup(t)
		t.Setenv("FAKE_STDERR", c.stderr)
		t.Setenv("FAKE_EXIT", "1")
		stdout, _, code := run("mail", "mailboxes", "--agent")
		env := decodeEnv(t, stdout)
		if code != c.exit || env.Status != "error" || env.Error.Code != c.code {
			t.Errorf("%q: exit %d code %v", c.stderr, code, env.Error)
		}
	}
}

func TestPermissionMessageGuides(t *testing.T) {
	setup(t)
	t.Setenv("FAKE_STDERR", "Not authorized to send Apple events to Notes. (-1743)")
	t.Setenv("FAKE_EXIT", "1")
	_, stderr, code := run("notes", "folders")
	if code != 5 || !strings.Contains(stderr, "시스템 설정") || !strings.Contains(stderr, "Notes") {
		t.Errorf("exit %d stderr %q", code, stderr)
	}
}

func TestMacOnly(t *testing.T) {
	setup(t)
	newRunner = func() osa.Runner { r := osa.New(); r.Goos = "linux"; return r }
	for _, args := range [][]string{{"mail", "mailboxes"}, {"notes", "folders"}, {"calendar", "list"}, {"verify"}, {"auth", "status"}} {
		stdout, _, code := run(append(args, "--agent")...)
		if code != 6 || decodeEnv(t, stdout).Error.Code != "mac_only" {
			t.Errorf("%v: exit %d: %s", args, code, stdout)
		}
	}
	// drive does not use osascript, but outside macOS it is mac_only too
	// unless the folder is overridden (tests, relocated library).
	t.Setenv(EnvDriveDir, "")
	stdout, _, code := run("drive", "ls", "--agent")
	if code != 6 || decodeEnv(t, stdout).Error.Code != "mac_only" {
		t.Errorf("drive: exit %d: %s", code, stdout)
	}
}

func TestVerifyAndAuth(t *testing.T) {
	e := setup(t)
	t.Setenv("FAKE_STDOUT", `{"accounts":1}`)
	stdout, _, code := run("verify", "--agent")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stdout)
	}
	var rows []map[string]any
	if err := json.Unmarshal(decodeEnv(t, stdout).Data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 || rows[0]["app"] != "Mail" || rows[3]["app"] != "iCloud 드라이브" || rows[0]["ok"] != true || rows[3]["ok"] != true {
		t.Errorf("rows = %v", rows)
	}

	// denied Mail → a row with a hint, not a crash; the guide goes to stderr
	t.Setenv("FAKE_STDERR", "Not authorized to send Apple events to Mail. (-1743)")
	t.Setenv("FAKE_EXIT", "1")
	stdout, stderr, code := run("verify")
	if code != 0 || !strings.Contains(stdout, "permission") || !strings.Contains(stderr, "tccutil") {
		t.Errorf("exit %d\nstdout %s\nstderr %s", code, stdout, stderr)
	}
	stdout, _, _ = run("auth", "status", "--agent")
	if !strings.Contains(stdout, `"status": "permission"`) || !strings.Contains(stdout, "자동화") {
		t.Errorf("auth status:\n%s", stdout)
	}
	_ = e

	stdout, _, code = run("auth", "logout", "--agent")
	if code != 0 || !strings.Contains(stdout, `"revoked": false`) {
		t.Errorf("logout exit %d: %s", code, stdout)
	}
	stdout, _, code = run("auth", "login", "--agent")
	if code != 0 {
		t.Errorf("login exit %d: %s", code, stdout)
	}
}

func TestDrive(t *testing.T) {
	e := setup(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(e.drive, "Docs"), 0o755))
	must(os.WriteFile(filepath.Join(e.drive, "Docs", "a.txt"), []byte("hello"), 0o644))
	must(os.WriteFile(filepath.Join(e.drive, "Docs", ".later.pdf.icloud"), []byte("x"), 0o644))
	must(os.WriteFile(filepath.Join(e.drive, "Docs", ".DS_Store"), []byte("x"), 0o644))

	stdout, _, code := run("drive", "ls", "Docs", "--agent")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stdout)
	}
	var rows []map[string]any
	must(json.Unmarshal(decodeEnv(t, stdout).Data, &rows))
	if len(rows) != 2 || rows[0]["name"] != "a.txt" || rows[1]["name"] != "later.pdf" || rows[1]["cloud_only"] != true {
		t.Errorf("rows = %v", rows)
	}

	local := t.TempDir()
	_, _, code = run("drive", "get", "Docs/a.txt", local)
	if b, _ := os.ReadFile(filepath.Join(local, "a.txt")); code != 0 || string(b) != "hello" {
		t.Errorf("get exit %d content %q", code, b)
	}
	// second get without --force refuses, with --force is closed until allowed
	_, _, code = run("drive", "get", "Docs/a.txt", local)
	if code != 3 {
		t.Errorf("덮어쓰기 거절 exit %d", code)
	}
	stdout, _, code = run("drive", "get", "Docs/a.txt", local, "--force", "--agent")
	if code != 2 || decodeEnv(t, stdout).Error.Code != "not_allowed" || !strings.Contains(stdout, "drive get --force") {
		t.Errorf("force exit %d: %s", code, stdout)
	}
	e.allow("drive get --force")
	must(os.WriteFile(filepath.Join(local, "a.txt"), []byte("old"), 0o644))
	_, _, code = run("drive", "get", "Docs/a.txt", local, "--force", "--yes")
	if b, _ := os.ReadFile(filepath.Join(local, "a.txt")); code != 0 || string(b) != "hello" {
		t.Errorf("allowed force exit %d content %q", code, b)
	}

	// put: new file ok, existing needs allow
	src := filepath.Join(local, "up.txt")
	must(os.WriteFile(src, []byte("up"), 0o644))
	_, _, code = run("drive", "put", src, "Docs/up.txt")
	if b, _ := os.ReadFile(filepath.Join(e.drive, "Docs", "up.txt")); code != 0 || string(b) != "up" {
		t.Errorf("put exit %d content %q", code, b)
	}
	stdout, _, code = run("drive", "put", src, "Docs/up.txt", "--force", "--agent")
	if code != 2 {
		t.Errorf("put --force exit %d: %s", code, stdout)
	}

	// cloud-only file, directory, missing
	_, _, code = run("drive", "get", "Docs/later.pdf", local)
	if code != 3 {
		t.Errorf("cloud-only exit %d", code)
	}
	_, _, code = run("drive", "get", "Docs", local)
	if code != 3 {
		t.Errorf("폴더 exit %d", code)
	}
	_, _, code = run("drive", "get", "Docs/none.txt", local)
	if code != 4 {
		t.Errorf("없는 파일 exit %d", code)
	}
}

func TestDriveStaysInside(t *testing.T) {
	e := setup(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("s"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(e.drive, "link")); err != nil {
		t.Fatal(err)
	}
	local := t.TempDir()
	for _, args := range [][]string{
		{"drive", "ls", "link"},
		{"drive", "get", "link/secret.txt", local},
		{"drive", "put", filepath.Join(local, "x"), "link/new.txt"},
	} {
		if args[1] == "put" {
			_ = os.WriteFile(args[2], []byte("x"), 0o644)
		}
		stdout, _, code := run(append(args, "--agent")...)
		if code != 3 || !strings.Contains(stdout, "밖") {
			t.Errorf("%v: exit %d: %s", args, code, stdout)
		}
	}
	// ".." cannot climb out: it is cleaned against the root
	_, abs, err := drivePath(nil, "x", "../../etc/passwd")
	if err != nil || !strings.HasPrefix(abs, e.drive) {
		t.Errorf("abs = %q err %v", abs, err)
	}
}

func TestHelpListsEverything(t *testing.T) {
	out, _, code := run("--help")
	if code != 0 {
		t.Fatal(code)
	}
	for _, w := range []string{"mail", "notes", "calendar", "drive", "auth", "verify"} {
		if !strings.Contains(out, w) {
			t.Errorf("--help에 %s가 없다", w)
		}
	}
}

func TestUsageErrorEnvelope(t *testing.T) {
	stdout, _, code := run("mail", "list", "--bogus", "--agent")
	if code != 3 || decodeEnv(t, stdout).Error.Code != "usage" {
		t.Errorf("exit %d: %s", code, stdout)
	}
}

// A value starting with "-" must reach the script as data: osascript option
// parsing is ended with "--" before the user's argv.
func TestDashValueIsData(t *testing.T) {
	e := setup(t)
	t.Setenv("FAKE_STDOUT", `[]`)
	_, _, code := run("notes", "list", "--folder", "-l", "--limit", "2")
	if got := e.called(); code != 0 || !reflect.DeepEqual(got, []string{"-l", "2"}) {
		t.Errorf("exit %d argv %q", code, got)
	}
}
