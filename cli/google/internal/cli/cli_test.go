package cli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// call은 가짜 서버가 받은 요청이다.
type call struct {
	Method, Path, Query string
	Body                []byte
}

type env struct {
	calls []call
	allow string
}

func (e *env) last() call { return e.calls[len(e.calls)-1] }

// setup은 상태 디렉터리·허용 목록을 격리하고 모든 API를 가짜 서버(/<api>/…)로 보낸다.
// handler가 nil이면 `{}`를 돌려준다.
func setup(t *testing.T, handler func(w http.ResponseWriter, c call)) *env {
	t.Helper()
	t.Setenv("GOOGLE_CLI_HOME", t.TempDir())
	for _, k := range []string{"GOOGLE_CLI_PROFILE", "GOOGLE_CLI_CLIENT_ID", "GOOGLE_CLI_CLIENT_SECRET", "GOOGLE_CLI_CLIENT_SECRET_FILE",
		"GOOGLE_CLI_REFRESH_TOKEN", "GOOGLE_CLI_AGENT_MODE", "GOOGLE_CLI_OUTPUT", "GOOGLE_CLI_CONFIG_DATA", "GOOGLE_CLI_TIMEOUT"} {
		t.Setenv(k, "")
	}
	e := &env{allow: filepath.Join(t.TempDir(), "allow.yaml")}
	t.Cleanup(guard.SetPathForTest(e.allow))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		c := call{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, b}
		e.calls = append(e.calls, c)
		w.Header().Set("Content-Type", "application/json")
		if handler != nil {
			handler(w, c)
			return
		}
		io.WriteString(w, `{}`)
	}))
	t.Cleanup(srv.Close)

	orig := cliutil.NewClient
	t.Cleanup(func() { cliutil.NewClient = orig })
	cliutil.NewClient = func(ctx context.Context, _ *config.Config) (*google.Client, error) {
		base := map[google.API]string{}
		for _, a := range append(google.APIs, google.DriveUpload) {
			base[a] = srv.URL + "/" + string(a)
		}
		return google.NewClient(google.Options{Tokens: google.StaticSource("tok"), BaseURL: base})
	}
	return e
}

// allow는 허용 목록에 명령 경로를 적는다(사람이 하는 일을 흉내 낸다).
func (e *env) open(t *testing.T, ops ...string) {
	t.Helper()
	var b strings.Builder
	b.WriteString("google-cli:\n")
	for _, o := range ops {
		b.WriteString("  - " + o + "\n")
	}
	if err := os.WriteFile(e.allow, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errb bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetIn(strings.NewReader(""))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

// data는 --agent 출력의 data를 꺼낸다.
func data(t *testing.T, out string) map[string]any {
	t.Helper()
	var env struct {
		Status string         `json:"status"`
		Data   map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil || env.Status != "success" {
		t.Fatalf("성공 봉투가 아니다: %v\n%s", err, out)
	}
	return env.Data
}

func mustBlocked(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("막혀야 하는 명령이 실행됐다")
	}
	var buf bytes.Buffer
	cliutil.PrintAgentError(&buf, err)
	if !strings.Contains(buf.String(), `"not_allowed"`) || cliutil.ExitCode(err) != 8 {
		t.Fatalf("not_allowed(8)가 아니다: %v / %s", err, buf.String())
	}
}

func TestHelpListsEveryCommandGroup(t *testing.T) {
	setup(t, nil)
	out, err := run(t, "--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"api", "auth", "calendar", "chat", "config", "drive", "gmail", "keep"} {
		if !strings.Contains(out, "  "+want+" ") {
			t.Errorf("--help에 %s 없음", want)
		}
	}
	// 모든 하위 명령이 도움말을 낼 수 있어야 한다.
	for _, args := range [][]string{
		{"gmail", "--help"}, {"gmail", "label", "--help"}, {"gmail", "message", "--help"}, {"gmail", "thread", "--help"}, {"gmail", "draft", "--help"},
		{"chat", "space", "--help"}, {"chat", "message", "--help"}, {"calendar", "event", "--help"}, {"drive", "permission", "--help"},
		{"keep", "note", "--help"}, {"auth", "--help"},
	} {
		if _, err := run(t, args...); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
}

func TestGmailReadCommands(t *testing.T) {
	body := base64.RawURLEncoding.EncodeToString([]byte("본문 글"))
	e := setup(t, func(w http.ResponseWriter, c call) {
		switch {
		case c.Path == "/gmail/users/me/messages" && c.Method == "GET":
			io.WriteString(w, `{"messages":[{"id":"m1","threadId":"t1"}],"nextPageToken":"NP"}`)
		case c.Path == "/gmail/users/me/messages/m1":
			io.WriteString(w, `{"id":"m1","threadId":"t1","snippet":"s","payload":{"mimeType":"multipart/mixed","headers":[{"name":"From","value":"a@x.com"},{"name":"Subject","value":"제목"},{"name":"Date","value":"d"}],"parts":[{"mimeType":"text/plain","body":{"data":"`+body+`"}},{"mimeType":"text/csv","filename":"r.csv","body":{"attachmentId":"A1","size":4}}]}}`)
		case c.Path == "/gmail/users/me/labels":
			io.WriteString(w, `{"labels":[{"id":"INBOX","name":"INBOX","type":"system"}]}`)
		default:
			io.WriteString(w, `{}`)
		}
	})

	out, err := run(t, "--agent", "gmail", "message", "list", "-q", "is:unread", "--details", "--max", "3")
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Data struct {
			Messages      []map[string]any `json:"messages"`
			NextPageToken string           `json:"nextPageToken"`
		}
		Meta map[string]any
	}
	json.Unmarshal([]byte(out), &env)
	if len(env.Data.Messages) != 1 || env.Data.Messages[0]["subject"] != "제목" || env.Data.Messages[0]["from"] != "a@x.com" || env.Data.NextPageToken != "NP" || env.Meta["truncated"] != true {
		t.Fatalf("list: %s", out)
	}
	if q := e.calls[0].Query; !strings.Contains(q, "q=is%3Aunread") || !strings.Contains(q, "maxResults=3") {
		t.Fatalf("list 쿼리: %s", q)
	}

	out, err = run(t, "--agent", "gmail", "message", "view", "m1")
	if err != nil {
		t.Fatal(err)
	}
	d := data(t, out)
	if d["text"] != "본문 글" || d["subject"] != "제목" || len(d["attachments"].([]any)) != 1 {
		t.Fatalf("view: %s", out)
	}

	if _, err := run(t, "gmail", "message", "view", "m1", "--format", "weird"); err == nil {
		t.Fatal("잘못된 --format은 오류")
	}

	out, err = run(t, "--agent", "gmail", "label", "list")
	if err != nil || !strings.Contains(out, `"INBOX"`) {
		t.Fatalf("labels: %v %s", err, out)
	}
	out, err = run(t, "gmail", "label", "list")
	if err != nil || !strings.HasPrefix(out, "ID") {
		t.Fatalf("human table: %v %q", err, out)
	}
}

func TestGmailSendIsGuardedAndSendsWhenOpened(t *testing.T) {
	e := setup(t, func(w http.ResponseWriter, c call) { io.WriteString(w, `{"id":"s1","threadId":"t9"}`) })
	args := []string{"--agent", "gmail", "send", "--to", "b@x.com", "--subject", "안녕", "--body", "내용"}

	_, err := run(t, args...)
	mustBlocked(t, err)
	if len(e.calls) != 0 {
		t.Fatalf("막힌 명령이 API를 불렀다: %v", e.calls)
	}
	_, err = run(t, "--agent", "gmail", "draft", "send", "d1")
	mustBlocked(t, err)

	e.open(t, "gmail send")
	out, err := run(t, args...)
	if err != nil {
		t.Fatal(err)
	}
	if data(t, out)["id"] != "s1" {
		t.Fatalf("send: %s", out)
	}
	var sent map[string]string
	json.Unmarshal(e.last().Body, &sent)
	raw, _ := base64.RawURLEncoding.DecodeString(sent["raw"])
	if e.last().Path != "/gmail/users/me/messages/send" || !strings.Contains(string(raw), "To: b@x.com") {
		t.Fatalf("send 요청: %s %s", e.last().Path, raw)
	}
	// "gmail send"를 열어도 초안 보내기는 따로 막혀 있다.
	_, err = run(t, "--agent", "gmail", "draft", "send", "d1")
	mustBlocked(t, err)
}

func TestGmailReplyFillsThreadFromOriginal(t *testing.T) {
	e := setup(t, func(w http.ResponseWriter, c call) {
		if c.Method == "GET" {
			io.WriteString(w, `{"id":"m1","threadId":"T7","payload":{"headers":[{"name":"From","value":"Boss <boss@x.com>"},{"name":"Subject","value":"보고서"},{"name":"Message-ID","value":"<abc@x>"}]}}`)
			return
		}
		io.WriteString(w, `{"id":"d1"}`)
	})
	if _, err := run(t, "--agent", "gmail", "draft", "create", "--reply-to-message", "m1", "--body", "확인했습니다"); err != nil {
		t.Fatal(err)
	}
	var sent struct {
		Message map[string]string `json:"message"`
	}
	json.Unmarshal(e.last().Body, &sent)
	raw, _ := base64.RawURLEncoding.DecodeString(sent.Message["raw"])
	for _, want := range []string{"To: Boss <boss@x.com>", "In-Reply-To: <abc@x>", "References: <abc@x>"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("%q 없음:\n%s", want, raw)
		}
	}
	if sent.Message["threadId"] != "T7" || !strings.Contains(string(raw), "Subject: =?UTF-8?q?Re:") {
		t.Errorf("thread/subject: %v\n%s", sent.Message, raw)
	}
}

func TestGmailModifyNeedsALabelChange(t *testing.T) {
	e := setup(t, nil)
	if _, err := run(t, "gmail", "message", "modify", "m1"); err == nil {
		t.Fatal("라벨 변경 없이는 오류")
	}
	if _, err := run(t, "--agent", "gmail", "message", "modify", "m1", "--remove-label", "UNREAD"); err != nil {
		t.Fatal(err)
	}
	if e.last().Path != "/gmail/users/me/messages/m1/modify" {
		t.Fatalf("modify: %+v", e.last())
	}
}

func TestDeleteCommandsAreClosedUntilAllowed(t *testing.T) {
	e := setup(t, nil)
	cases := []struct {
		op   string
		args []string
		path string
	}{
		{"gmail message delete", []string{"gmail", "message", "delete", "m1"}, "/gmail/users/me/messages/m1"},
		{"gmail draft delete", []string{"gmail", "draft", "delete", "d1"}, "/gmail/users/me/drafts/d1"},
		{"gmail label delete", []string{"gmail", "label", "delete", "L1"}, "/gmail/users/me/labels/L1"},
		{"calendar event delete", []string{"calendar", "event", "delete", "e1"}, "/calendar/calendars/primary/events/e1"},
		{"drive delete", []string{"drive", "delete", "f1"}, "/drive/files/f1"},
		{"drive empty-trash", []string{"drive", "empty-trash"}, "/drive/files/trash"},
		{"drive permission delete", []string{"drive", "permission", "delete", "f1", "p1"}, "/drive/files/f1/permissions/p1"},
		{"chat message delete", []string{"chat", "message", "delete", "spaces/AA/messages/BB"}, "/chat/spaces/AA/messages/BB"},
		{"keep note delete", []string{"keep", "note", "delete", "notes/N1"}, "/keep/notes/N1"},
	}
	for _, c := range cases {
		_, err := run(t, append([]string{"--agent"}, c.args...)...)
		mustBlocked(t, err)
	}
	if len(e.calls) != 0 {
		t.Fatalf("막힌 삭제가 API를 불렀다: %v", e.calls)
	}

	var ops []string
	for _, c := range cases {
		ops = append(ops, c.op)
	}
	e.open(t, ops...)
	for _, c := range cases {
		out, err := run(t, append([]string{"--agent"}, c.args...)...)
		if err != nil {
			t.Fatalf("%s: %v", c.op, err)
		}
		if got := e.last(); got.Method != "DELETE" || got.Path != c.path {
			t.Errorf("%s: %+v, want DELETE %s", c.op, got, c.path)
		}
		if data(t, out)["action"] != "deleted" {
			t.Errorf("%s: %s", c.op, out)
		}
	}
}

func TestDeleteAsksForConfirmationOutsideAgentMode(t *testing.T) {
	e := setup(t, nil)
	e.open(t, "drive delete")
	if _, err := run(t, "drive", "delete", "f1"); err == nil {
		t.Fatal("확인 입력이 없으면(빈 stdin) 취소돼야 한다")
	}
	if len(e.calls) != 0 {
		t.Fatalf("취소했는데 호출했다: %v", e.calls)
	}
	if _, err := run(t, "drive", "delete", "f1", "--yes"); err != nil {
		t.Fatal(err)
	}
	if e.last().Method != "DELETE" {
		t.Fatalf("--yes: %+v", e.last())
	}
}

func TestDeleteArgumentCannotEscapeThePath(t *testing.T) {
	e := setup(t, nil)
	e.open(t, "gmail label delete")
	if _, err := run(t, "--agent", "gmail", "label", "delete", "../x"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "--agent", "gmail", "label", "delete", "a/b"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(e.last().Path, "/labels/a%2Fb") {
		t.Fatalf("슬래시가 경로 마디를 늘렸다: %s", e.last().Path)
	}
}

func TestCalendarNotifyIsGuarded(t *testing.T) {
	e := setup(t, func(w http.ResponseWriter, c call) {
		io.WriteString(w, `{"id":"e1","summary":"회의","htmlLink":"L"}`)
	})
	base := []string{"--agent", "calendar", "event", "create", "--summary", "회의", "--start", "2026-12-11T10:00:00+09:00", "--end", "2026-12-11T11:00:00+09:00", "--attendee", "a@x.com", "--meet"}

	if _, err := run(t, base...); err != nil {
		t.Fatal(err)
	}
	c := e.last()
	if c.Path != "/calendar/calendars/primary/events" || !strings.Contains(c.Query, "sendUpdates=none") || !strings.Contains(c.Query, "conferenceDataVersion=1") {
		t.Fatalf("기본은 알림 없이: %+v", c)
	}

	n := len(e.calls)
	_, err := run(t, append(base, "--notify", "all")...)
	mustBlocked(t, err)
	if len(e.calls) != n {
		t.Fatal("막힌 알림 일정이 API를 불렀다")
	}
	e.open(t, "calendar event create --notify")
	if _, err := run(t, append(base, "--notify", "all")...); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.last().Query, "sendUpdates=all") {
		t.Fatalf("notify: %+v", e.last())
	}
	if _, err := run(t, append(base, "--notify", "bogus")...); err == nil {
		t.Fatal("잘못된 --notify는 오류")
	}
	if _, err := run(t, "calendar", "event", "create", "--summary", "x"); err == nil {
		t.Fatal("시각이 없으면 오류")
	}
	// 종일 일정
	if _, err := run(t, "--agent", "calendar", "event", "create", "--summary", "휴가", "--start", "2026-12-24", "--end", "2026-12-26"); err != nil {
		t.Fatal(err)
	}
	var body map[string]map[string]string
	json.Unmarshal(e.last().Body, &body)
	if body["start"]["date"] != "2026-12-24" {
		t.Fatalf("종일: %s", e.last().Body)
	}
}

func TestCalendarListAndRespond(t *testing.T) {
	e := setup(t, func(w http.ResponseWriter, c call) {
		if c.Method == "GET" && strings.HasSuffix(c.Path, "/events/e1") {
			io.WriteString(w, `{"id":"e1","attendees":[{"email":"me@x.com","self":true,"responseStatus":"needsAction"}]}`)
			return
		}
		io.WriteString(w, `{"items":[{"id":"e1","summary":"회의","start":{"dateTime":"2026-12-11T10:00:00+09:00"},"end":{"dateTime":"2026-12-11T11:00:00+09:00"}}],"id":"e1"}`)
	})
	out, err := run(t, "--agent", "calendar", "event", "list", "--from", "2026-12-11T00:00:00+09:00", "--to", "2026-12-12T00:00:00+09:00")
	if err != nil || !strings.Contains(out, `"events"`) {
		t.Fatalf("list: %v %s", err, out)
	}
	if q := e.last().Query; !strings.Contains(q, "singleEvents=true") || !strings.Contains(q, "orderBy=startTime") {
		t.Fatalf("list 쿼리: %s", q)
	}
	if _, err := run(t, "calendar", "event", "list", "--from", "내일"); err == nil {
		t.Fatal("잘못된 시각은 오류")
	}
	if _, err := run(t, "--agent", "calendar", "event", "respond", "e1", "--status", "declined"); err != nil {
		t.Fatal(err)
	}
	if e.last().Method != "PATCH" || !strings.Contains(string(e.last().Body), `"declined"`) {
		t.Fatalf("respond: %+v", e.last())
	}
	if _, err := run(t, "calendar", "event", "respond", "e1"); err == nil {
		t.Fatal("--status 없이는 오류")
	}
}

func TestDriveCommands(t *testing.T) {
	e := setup(t, func(w http.ResponseWriter, c call) {
		switch {
		case c.Path == "/drive/files" && c.Method == "GET":
			io.WriteString(w, `{"files":[{"id":"f1","name":"보고서.pdf","mimeType":"application/pdf","size":"10"}]}`)
		case c.Path == "/drive/files/f1" && c.Method == "GET" && strings.Contains(c.Query, "alt=media"):
			io.WriteString(w, "파일내용")
		case c.Path == "/drive/files/f1" && c.Method == "GET":
			io.WriteString(w, `{"id":"f1","name":"a","parents":["old1","old2"]}`)
		default:
			io.WriteString(w, `{"id":"f1","name":"a"}`)
		}
	})
	out, err := run(t, "--agent", "drive", "list", "--name", "보고서'", "--parent", "P1", "--query", "mimeType='application/pdf'")
	if err != nil || !strings.Contains(out, "보고서.pdf") {
		t.Fatalf("list: %v %s", err, out)
	}
	q := e.last().Query
	if !strings.Contains(q, "trashed+%3D+false") || !strings.Contains(q, `%5C%27`) || !strings.Contains(q, "%27P1%27+in+parents") {
		t.Fatalf("q 조립(따옴표 이스케이프 포함): %s", q)
	}

	src := filepath.Join(t.TempDir(), "hello.txt")
	os.WriteFile(src, []byte("업로드 내용"), 0o600)
	if _, err := run(t, "--agent", "drive", "upload", src, "--parent", "P1"); err != nil {
		t.Fatal(err)
	}
	if e.last().Path != "/drive-upload/files" || !strings.Contains(string(e.last().Body), `"name":"hello.txt"`) || !strings.Contains(string(e.last().Body), "업로드 내용") || !strings.Contains(string(e.last().Body), "text/plain") {
		t.Fatalf("upload: %s %s", e.last().Path, e.last().Body)
	}

	dst := filepath.Join(t.TempDir(), "out.bin")
	if _, err := run(t, "--agent", "drive", "download", "f1", "--output", dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "파일내용" {
		t.Fatalf("download: %q", b)
	}
	if _, err := run(t, "--agent", "drive", "download", "f1", "--output", "-"); err == nil {
		t.Fatal("--agent에서 stdout 내려받기는 거부")
	}

	if _, err := run(t, "--agent", "drive", "move", "f1", "--to", "NEW"); err != nil {
		t.Fatal(err)
	}
	if q := e.last().Query; !strings.Contains(q, "addParents=NEW") || !strings.Contains(q, "removeParents=old1%2Cold2") {
		t.Fatalf("move: %s", q)
	}
	if _, err := run(t, "--agent", "drive", "trash", "f1"); err != nil || !strings.Contains(string(e.last().Body), `"trashed":true`) {
		t.Fatalf("trash: %v %s", err, e.last().Body)
	}
}

func TestDrivePublicSharingIsGuarded(t *testing.T) {
	e := setup(t, func(w http.ResponseWriter, c call) { io.WriteString(w, `{"id":"p1","type":"anyone","role":"reader"}`) })

	if _, err := run(t, "--agent", "drive", "permission", "share", "f1", "--type", "user", "--email", "a@x.com", "--role", "writer"); err != nil {
		t.Fatalf("특정 사용자 공유는 열려 있어야 한다: %v", err)
	}
	if !strings.Contains(e.last().Query, "sendNotificationEmail=false") {
		t.Fatalf("share: %+v", e.last())
	}
	n := len(e.calls)
	for _, a := range [][]string{
		{"--agent", "drive", "permission", "share", "f1", "--type", "anyone"},
		{"--agent", "drive", "permission", "share", "f1", "--type", "domain", "--domain", "x.com"},
	} {
		_, err := run(t, a...)
		mustBlocked(t, err)
	}
	if len(e.calls) != n {
		t.Fatal("막힌 공유가 API를 불렀다")
	}
	_, err := run(t, "--agent", "drive", "permission", "share", "f1", "--email", "a@x.com", "--notify")
	mustBlocked(t, err)
	e.open(t, "drive permission share --notify", "drive permission share --public")
	if _, err = run(t, "--agent", "drive", "permission", "share", "f1", "--email", "a@x.com", "--notify"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "--agent", "drive", "permission", "share", "f1", "--type", "anyone"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "--agent", "drive", "permission", "share", "f1", "--type", "user"); err == nil {
		t.Fatal("user에 --email이 없으면 오류")
	}
}

func TestChatAndKeepNeedWorkspaceHint(t *testing.T) {
	e := setup(t, func(w http.ResponseWriter, c call) {
		if strings.HasPrefix(c.Path, "/chat") && c.Method == "GET" || strings.HasPrefix(c.Path, "/keep") {
			w.WriteHeader(403)
			io.WriteString(w, `{"error":{"code":403,"message":"The caller does not have permission","status":"PERMISSION_DENIED"}}`)
			return
		}
		io.WriteString(w, `{"name":"spaces/AA/messages/BB"}`)
	})
	for _, args := range [][]string{{"chat", "space", "list"}, {"keep", "note", "list"}} {
		_, err := run(t, append([]string{"--agent"}, args...)...)
		if err == nil {
			t.Fatalf("%v: 403이어야 한다", args)
		}
		var buf bytes.Buffer
		cliutil.PrintAgentError(&buf, err)
		if !strings.Contains(buf.String(), `"account_type"`) || !strings.Contains(buf.String(), "워크스페이스") || cliutil.ExitCode(err) != 7 {
			t.Fatalf("%v: 계정 종류 안내가 없다: %s", args, buf.String())
		}
	}
	// 드라이브 403은 계정 안내가 붙지 않는다.
	if got := cliutil.WrapAPI(&google.APIError{API: google.Drive, StatusCode: 403}); strings.Contains(got.Error(), "워크스페이스") {
		t.Fatal("드라이브에 계정 안내가 붙었다")
	}

	n := len(e.calls)
	_, err := run(t, "--agent", "chat", "message", "send", "spaces/AA", "--text", "안녕")
	mustBlocked(t, err)
	if len(e.calls) != n {
		t.Fatal("막힌 챗 보내기가 API를 불렀다")
	}
	_, err = run(t, "--agent", "chat", "message", "update", "spaces/AA/messages/BB", "--text", "수정")
	mustBlocked(t, err)
	e.open(t, "chat message send")
	if _, err := run(t, "--agent", "chat", "message", "send", "spaces/AA", "--text", "안녕", "--thread", "spaces/AA/threads/T"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(e.last().Body), `"text":"안녕"`) {
		t.Fatalf("send: %s", e.last().Body)
	}
	if _, err := run(t, "chat", "message", "send", "spaces/AA"); err == nil {
		t.Fatal("본문이 없으면 오류")
	}
}

func TestKeepCreate(t *testing.T) {
	e := setup(t, func(w http.ResponseWriter, c call) { io.WriteString(w, `{"name":"notes/N1","title":"장보기"}`) })
	out, err := run(t, "--agent", "keep", "note", "create", "--title", "장보기", "--item", "우유", "--item", "달걀")
	if err != nil || data(t, out)["name"] != "notes/N1" {
		t.Fatalf("create: %v %s", err, out)
	}
	if !strings.Contains(string(e.last().Body), `"listItems"`) {
		t.Fatalf("body: %s", e.last().Body)
	}
	if _, err := run(t, "keep", "note", "create"); err == nil {
		t.Fatal("아무것도 없으면 오류")
	}
	if _, err := run(t, "keep", "note", "view", "notes/../x"); err == nil {
		t.Fatal("잘못된 메모 이름은 호출 전에 거부")
	}
}

func TestAPICommandGate(t *testing.T) {
	e := setup(t, func(w http.ResponseWriter, c call) { io.WriteString(w, `{"labels":[]}`) })
	out, err := run(t, "--agent", "api", "users/me/labels", "-f", "maxResults=1")
	if err != nil || !strings.Contains(out, `"labels"`) {
		t.Fatalf("GET: %v %s", err, out)
	}
	if e.last().Path != "/gmail/users/me/labels" || e.last().Query != "maxResults=1" {
		t.Fatalf("GET 요청: %+v", e.last())
	}
	out, err = run(t, "--agent", "api", "--api", "drive", "files", "-f", "pageSize=2")
	if err != nil || e.last().Path != "/drive/files" {
		t.Fatalf("drive api: %v %s", err, out)
	}

	n := len(e.calls)
	_, err = run(t, "--agent", "api", "-X", "POST", "users/me/labels", "--input", "-")
	mustBlocked(t, err)
	_, err = run(t, "--agent", "api", "-X", "DELETE", "users/me/labels/L1")
	mustBlocked(t, err)
	e.open(t, "api POST", "api DELETE")
	_, err = run(t, "--agent", "api", "-X", "DELETE", "users/me/labels/L1")
	mustBlocked(t, err) // DELETE는 허용 목록으로도 열리지 않는다
	if len(e.calls) != n {
		t.Fatalf("막힌 api 호출이 나갔다: %v", e.calls[n:])
	}
	if _, err := run(t, "--agent", "api", "--api", "nope", "x"); err == nil {
		t.Fatal("알 수 없는 --api는 오류")
	}
	if _, err := run(t, "--agent", "api", "https://evil.example/x"); err == nil {
		t.Fatal("절대 URL은 거부")
	}
}

func TestAuthStatusAndConfigShowMaskSecrets(t *testing.T) {
	setup(t, nil)
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "cid.apps.googleusercontent.com")
	t.Setenv("GOOGLE_CLI_CLIENT_SECRET", "GOCSPX-supersecretvalue")
	t.Setenv("GOOGLE_CLI_REFRESH_TOKEN", "1//refresh-secret")

	for _, args := range [][]string{{"--agent", "auth", "status"}, {"--agent", "config", "show"}, {"config", "show"}} {
		out, err := run(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{"supersecretvalue", "refresh-secret"} {
			if strings.Contains(out, secret) {
				t.Fatalf("%v: 비밀 값이 출력에 샜다: %s", args, out)
			}
		}
	}
	out, _ := run(t, "--agent", "auth", "status")
	d := data(t, out)
	if d["loggedIn"] != true || d["tokenSource"] != "config" || d["clientConfigured"] != true {
		t.Fatalf("status: %s", out)
	}
}

func TestConfigDataEnvReplacesConfigFile(t *testing.T) {
	setup(t, nil)
	t.Setenv("GOOGLE_CLI_CONFIG_DATA", "default:\n  client_id: from-env\n  refresh_token: rt\n  profile: work\n  scopes:\n    gmail: readonly\n")
	// 파일이 있어도 env가 이긴다
	dir, _ := config.StateDir()
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("default:\n  client_id: from-file\n"), 0o600)

	cfg, err := config.Load(NewRootCmd().Flags())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.ClientID != "from-env" || cfg.Default.Profile != "work" {
		t.Fatalf("env가 파일보다 앞서야 한다: %+v", cfg.Default)
	}
	if p, _ := cfg.ScopeProfile(nil); len(p) != 1 || p[google.SvcGmail] != google.LevelReadonly {
		t.Fatalf("scopes: %v", p)
	}
	t.Setenv("GOOGLE_CLI_CONFIG_DATA", "default: [not a map")
	if _, err := config.Load(NewRootCmd().Flags()); err == nil || strings.Contains(err.Error(), "not a map") {
		t.Fatalf("YAML 오류에 값이 실리면 안 된다: %v", err)
	}
}

func TestMissingClientAndLoginAreAuthErrors(t *testing.T) {
	setup(t, nil)
	cliutil.NewClient = cliutilOriginal
	_, err := run(t, "--agent", "gmail", "profile")
	if err == nil || cliutil.ExitCode(err) != 2 {
		t.Fatalf("클라이언트가 없으면 auth(2): %v", err)
	}
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "cid")
	_, err = run(t, "--agent", "gmail", "profile")
	if err == nil || cliutil.ExitCode(err) != 2 || !strings.Contains(cliutil.HumanMessage(err), "auth login") {
		t.Fatalf("토큰이 없으면 로그인 안내: %v", err)
	}
}

var cliutilOriginal = cliutil.NewClient
