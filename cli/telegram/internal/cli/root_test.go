// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/telegram"
)

// fakeBot은 가짜 봇 API 서버다. 받은 호출(메서드·폼)을 기록한다.
type fakeBot struct {
	mu    sync.Mutex
	calls []call
	reply map[string]string // 메서드 → result JSON
	srv   *httptest.Server
}

type call struct {
	Method string
	Form   url.Values
}

func newFakeBot(t *testing.T, reply map[string]string) *fakeBot {
	f := &fakeBot{reply: reply}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		m := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		f.mu.Lock()
		f.calls = append(f.calls, call{Method: m, Form: r.PostForm})
		res, ok := f.reply[m]
		f.mu.Unlock()
		if !ok {
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"ok":false,"error_code":404,"description":"Not Found"}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":` + res + `}`))
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeBot) methods() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var ms []string
	for _, c := range f.calls {
		ms = append(ms, c.Method)
	}
	return ms
}

func (f *fakeBot) last() call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[len(f.calls)-1]
}

// env는 설정 파일을 임시 경로에 쓰고 TELEGRAM_CLI_* 환경변수를 비운 뒤 그 경로를 돌려준다.
func env(t *testing.T, yaml string) string {
	t.Helper()
	for _, k := range []string{"TELEGRAM_CLI_CONFIG_DATA", "TELEGRAM_CLI_BOT_TOKEN", "TELEGRAM_CLI_API_ID", "TELEGRAM_CLI_API_HASH",
		"TELEGRAM_CLI_SESSION", "TELEGRAM_CLI_PROFILE", "TELEGRAM_CLI_BASE_URL", "TELEGRAM_CLI_OUTPUT", "TELEGRAM_CLI_AGENT_MODE"} {
		t.Setenv(k, "")
	}
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func botCfg(f *fakeBot) string {
	return "default:\n  bot_token: \"123:SECRET\"\n  base_url: " + f.srv.URL + "\n"
}

// allow는 허용 목록 파일을 만들어 guard가 그것을 읽게 한다(빈 문자열이면 파일 없음).
func allow(t *testing.T, content string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "allow.yaml")
	if content != "" {
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(guard.SetPathForTest(p))
}

func run(t *testing.T, cfgPath string, args ...string) (string, string, error) {
	t.Helper()
	cmd := newRootCmd()
	var out, errb bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetIn(strings.NewReader(""))
	cmd.SetArgs(append([]string{"--config", cfgPath}, args...))
	err := cmd.Execute()
	return out.String(), errb.String(), err
}

func envelope(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("JSON 아님: %v\n%s", err, s)
	}
	return m
}

func collect(c *cobra.Command, prefix string, out *[]string) {
	for _, sub := range c.Commands() {
		p := strings.TrimSpace(prefix + " " + sub.Name())
		*out = append(*out, p)
		collect(sub, p, out)
	}
}

func TestHelpListsAllCommands(t *testing.T) {
	var all []string
	collect(newRootCmd(), "", &all)
	want := []string{
		"api", "auth login", "auth status", "auth logout", "config init", "config profile list",
		"bot me", "bot send", "bot send-file", "bot edit", "bot forward", "bot action", "bot pin", "bot unpin", "bot delete",
		"bot updates", "bot webhook set", "bot webhook info", "bot chat info", "bot chat members-count", "bot chat admins",
		"bot chat member", "bot file info", "bot file download",
		"user me", "user dialogs", "user history", "user send", "user search", "user contacts", "user resolve",
	}
	have := map[string]bool{}
	for _, p := range all {
		have[p] = true
	}
	for _, w := range want {
		if !have[w] {
			t.Errorf("명령 %q이(가) 없다", w)
		}
	}
	help := newRootCmd()
	var out bytes.Buffer
	help.SetOut(&out)
	help.SetArgs([]string{"--help"})
	if err := help.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"bot", "user", "auth", "api", "config"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("--help에 %q 없음", w)
		}
	}
}

func TestBotMeAgentJSON(t *testing.T) {
	f := newFakeBot(t, map[string]string{"getMe": `{"id":1,"is_bot":true,"first_name":"Hive","username":"hive_bot"}`})
	cfg := env(t, botCfg(f))
	out, _, err := run(t, cfg, "--agent", "bot", "me")
	if err != nil {
		t.Fatal(err)
	}
	env := envelope(t, out)
	if env["status"] != "success" || env["data"].(map[string]any)["username"] != "hive_bot" {
		t.Errorf("env = %v", env)
	}
	if strings.Contains(out, "SECRET") {
		t.Error("출력에 토큰이 나왔다")
	}
	human, _, err := run(t, cfg, "bot", "me")
	if err != nil || !strings.Contains(human, "hive_bot") || !strings.Contains(human, "FIELD") {
		t.Errorf("human = %q %v", human, err)
	}
}

func TestBotSendFlagsAndStdin(t *testing.T) {
	f := newFakeBot(t, map[string]string{"sendMessage": `{"message_id":9,"chat":{"id":-100,"type":"supergroup","title":"T"},"date":1,"text":"hi"}`})
	cfg := env(t, botCfg(f))
	out, _, err := run(t, cfg, "--agent", "bot", "send", "--parse-mode", "HTML", "--reply-to", "3", "--silent", "--", "-100", "hello", "world")
	if err != nil {
		t.Fatal(err)
	}
	c := f.last()
	if c.Method != "sendMessage" || c.Form.Get("text") != "hello world" || c.Form.Get("parse_mode") != "HTML" ||
		c.Form.Get("reply_to_message_id") != "3" || c.Form.Get("disable_notification") != "true" || c.Form.Get("chat_id") != "-100" {
		t.Errorf("call = %+v", c)
	}
	if envelope(t, out)["data"].(map[string]any)["message_id"].(float64) != 9 {
		t.Errorf("out = %s", out)
	}
	// 표준 입력
	cmd := newRootCmd()
	var ob bytes.Buffer
	cmd.SetOut(&ob)
	cmd.SetIn(strings.NewReader("본문 한 줄\n"))
	cmd.SetArgs([]string{"--config", cfg, "--agent", "bot", "send", "--", "-100", "-"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if f.last().Form.Get("text") != "본문 한 줄" {
		t.Errorf("stdin text = %q", f.last().Form.Get("text"))
	}
}

func TestBotUpdatesAndOffset(t *testing.T) {
	f := newFakeBot(t, map[string]string{"getUpdates": `[{"update_id":5,"message":{"message_id":1,"from":{"id":2,"is_bot":false,"first_name":"A","username":"a"},"chat":{"id":2,"type":"private"},"date":1,"text":"hello"}}]`})
	cfg := env(t, botCfg(f))
	out, _, err := run(t, cfg, "--agent", "bot", "updates", "--offset", "5", "--limit", "10", "--allowed", "message,callback_query")
	if err != nil {
		t.Fatal(err)
	}
	e := envelope(t, out)
	if int(e["meta"].(map[string]any)["total"].(float64)) != 1 || len(e["data"].([]any)) != 1 {
		t.Errorf("env = %v", e)
	}
	c := f.last()
	if c.Form.Get("offset") != "5" || c.Form.Get("limit") != "10" || c.Form.Get("allowed_updates") != `["message","callback_query"]` {
		t.Errorf("form = %v", c.Form)
	}
	human, _, _ := run(t, cfg, "bot", "updates")
	if !strings.Contains(human, "UPDATE_ID") || !strings.Contains(human, "hello") {
		t.Errorf("human = %q", human)
	}
}

func TestBotDeleteGuarded(t *testing.T) {
	f := newFakeBot(t, map[string]string{"deleteMessage": `true`})
	cfg := env(t, botCfg(f))
	allow(t, "")
	_, _, err := run(t, cfg, "bot", "delete", "1", "2")
	if !guard.IsNotAllowed(err) || cliutil.ExitCode(err) != 2 {
		t.Fatalf("err = %v", err)
	}
	if len(f.methods()) != 0 {
		t.Errorf("막힌 명령이 서버를 불렀다: %v", f.methods())
	}
	allow(t, "telegram-cli:\n  - bot delete\n")
	out, _, err := run(t, cfg, "--agent", "bot", "delete", "1", "2")
	if err != nil {
		t.Fatal(err)
	}
	if f.last().Method != "deleteMessage" || f.last().Form.Get("message_id") != "2" || envelope(t, out)["status"] != "success" {
		t.Errorf("call = %+v out=%s", f.last(), out)
	}
}

func TestAPICommandGate(t *testing.T) {
	f := newFakeBot(t, map[string]string{"getChat": `{"id":1,"type":"private"}`, "sendMessage": `{"message_id":1}`, "deleteMessage": `true`, "close": `true`})
	cfg := env(t, botCfg(f))
	allow(t, "")
	// 읽기는 그대로
	out, _, err := run(t, cfg, "--agent", "api", "getChat", "-f", "chat_id=@ch")
	if err != nil || f.last().Form.Get("chat_id") != "@ch" || envelope(t, out)["data"].(map[string]any)["type"] != "private" {
		t.Fatalf("%v %s", err, out)
	}
	// 쓰기는 허용 목록 없이는 막힘, 서버 안 부름
	n := len(f.methods())
	if _, _, err := run(t, cfg, "api", "sendMessage", "-f", "chat_id=1", "-f", "text=x"); !guard.IsNotAllowed(err) {
		t.Fatalf("sendMessage 막혀야: %v", err)
	}
	if len(f.methods()) != n {
		t.Error("막힌 호출이 서버로 나갔다")
	}
	// 허용하면 열림
	allow(t, "telegram-cli:\n  - api sendMessage\n  - api deleteMessage\n  - api close\n")
	if _, _, err := run(t, cfg, "api", "sendMessage", "-f", "chat_id=1", "-f", "text=x"); err != nil {
		t.Fatalf("허용된 sendMessage: %v", err)
	}
	// delete*·close는 허용 목록으로도 안 열림
	for _, m := range []string{"deleteMessage", "close"} {
		_, _, err := run(t, cfg, "api", m)
		if err == nil || cliutil.ExitCode(err) != 2 {
			t.Errorf("%s는 늘 막혀야 한다: %v", m, err)
		}
	}
	if _, _, err := run(t, cfg, "api", "get Me"); err == nil {
		t.Error("이름 형식 오류여야 한다")
	}
	// --input JSON
	in := filepath.Join(t.TempDir(), "p.json")
	_ = os.WriteFile(in, []byte(`{"chat_id":7,"reply_markup":{"inline_keyboard":[]}}`), 0o600)
	if _, _, err := run(t, cfg, "api", "sendMessage", "--input", in, "-f", "text=y"); err != nil {
		t.Fatal(err)
	}
	if f.last().Form.Get("chat_id") != "7" || f.last().Form.Get("reply_markup") != `{"inline_keyboard":[]}` {
		t.Errorf("form = %v", f.last().Form)
	}
}

func TestAPIErrorExitCodes(t *testing.T) {
	f := newFakeBot(t, map[string]string{})
	cfg := env(t, botCfg(f))
	_, _, err := run(t, cfg, "bot", "chat", "info", "1")
	var ae *telegram.APIError
	if !errors.As(err, &ae) || cliutil.ExitCode(err) != 4 {
		t.Fatalf("404 → 종료 코드 4: %v", err)
	}
	for _, c := range []struct {
		err  error
		code string
		exit int
	}{
		{&telegram.APIError{Code: 401}, "unauthorized", 3},
		{&telegram.APIError{Code: 403}, "forbidden", 3},
		{&telegram.APIError{Code: 400}, "invalid_argument", 5},
		{&telegram.FloodWaitError{Wait: 5}, "rate_limited", 7},
		{telegram.ErrNotLoggedIn, "unauthorized", 3},
		{errors.New("x"), "error", 1},
	} {
		var b bytes.Buffer
		cliutil.PrintAgentError(&b, c.err)
		if cliutil.ExitCode(c.err) != c.exit || envelope(t, b.String())["error"].(map[string]any)["code"] != c.code {
			t.Errorf("%v → %s (%d)", c.err, b.String(), cliutil.ExitCode(c.err))
		}
	}
}

func TestMissingBotToken(t *testing.T) {
	cfg := env(t, "default:\n  timeout: 5\n")
	_, _, err := run(t, cfg, "bot", "me")
	if err == nil || !strings.Contains(err.Error(), "봇 토큰") {
		t.Errorf("err = %v", err)
	}
}

func TestProfilesAndEnvOverride(t *testing.T) {
	f1 := newFakeBot(t, map[string]string{"getMe": `{"id":1,"first_name":"one"}`})
	f2 := newFakeBot(t, map[string]string{"getMe": `{"id":2,"first_name":"two"}`})
	cfg := env(t, "default:\n  bot_token: t1\n  base_url: "+f1.srv.URL+"\nprofiles:\n  work:\n    bot_token: t2\n")
	// work 프로필은 default.base_url을 쓰되 토큰은 자기 것 — 같은 서버로 가므로 토큰으로 가른다
	out, _, err := run(t, cfg, "--agent", "--profile", "work", "bot", "me")
	if err != nil || !strings.Contains(out, `"one"`) {
		t.Fatalf("%v %s", err, out)
	}
	if !strings.Contains(f1.calls[0].Method, "getMe") {
		t.Error("호출 기록 없음")
	}
	// 환경변수 덮기
	t.Setenv("TELEGRAM_CLI_BASE_URL", f2.srv.URL)
	out, _, err = run(t, cfg, "--agent", "bot", "me")
	if err != nil || !strings.Contains(out, `"two"`) {
		t.Fatalf("env base_url: %v %s", err, out)
	}
	// 모르는 프로필
	_, _, err = run(t, cfg, "--profile", "nope", "bot", "me")
	if err == nil || cliutil.ExitCode(err) != 5 {
		t.Errorf("모르는 프로필 → 5: %v", err)
	}
	// profile list는 값을 내지 않는다
	out, _, err = run(t, cfg, "--agent", "config", "profile", "list")
	if err != nil || strings.Contains(out, "t1") || strings.Contains(out, "t2") || !strings.Contains(out, `"work"`) {
		t.Errorf("profile list = %s %v", out, err)
	}
}

func TestConfigDataEnvReadOnly(t *testing.T) {
	f := newFakeBot(t, map[string]string{"getMe": `{"id":1,"first_name":"env"}`})
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := env(t, "default:\n  bot_token: file-token\n")
	t.Setenv("TELEGRAM_CLI_CONFIG_DATA", "default:\n  bot_token: env-token\n  base_url: "+f.srv.URL+"\n")
	out, _, err := run(t, cfg, "--agent", "bot", "me")
	if err != nil || !strings.Contains(out, `"env"`) {
		t.Fatalf("env 설정으로 동작해야: %v %s", err, out)
	}
	if !strings.Contains(f.calls[0].Method, "getMe") {
		t.Error("서버 호출 없음")
	}
	before, _ := os.ReadFile(cfg)
	_, _, err = run(t, cfg, "config", "init", "--bot-token", "x")
	if err == nil || cliutil.ExitCode(err) != 2 || !strings.Contains(err.Error(), "TELEGRAM_CLI_CONFIG_DATA") {
		t.Errorf("config init은 2로 거절: %v", err)
	}
	if _, _, err := run(t, cfg, "auth", "login"); err == nil || cliutil.ExitCode(err) != 2 {
		t.Errorf("auth login도 2로 거절: %v", err)
	}
	after, _ := os.ReadFile(cfg)
	if string(before) != string(after) {
		t.Error("env가 있는데 파일이 바뀌었다")
	}
	if entries, _ := os.ReadDir(home); len(entries) != 0 {
		t.Errorf("HOME에 파일이 생겼다: %v", entries)
	}
	t.Setenv("TELEGRAM_CLI_CONFIG_DATA", ":::\n\t[not yaml")
	_, _, err = run(t, cfg, "bot", "me")
	if err == nil || !strings.Contains(err.Error(), "TELEGRAM_CLI_CONFIG_DATA") || strings.Contains(err.Error(), "not yaml") {
		t.Errorf("깨진 YAML 오류: %v", err)
	}
}

func TestConfigInitSavesOnlyGiven(t *testing.T) {
	cfg := env(t, "output:\n  format: json\nprofiles:\n  other:\n    bot_token: keep\n")
	if _, _, err := run(t, cfg, "config", "init", "--bot-token", "123:abc", "--api-id", "42", "--api-hash", "hh"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := run(t, cfg, "--profile", "acct2", "config", "init", "--session", "SESS"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(cfg)
	s := string(b)
	for _, w := range []string{"bot_token: 123:abc", "api_id: 42", "api_hash: hh", "format: json", "bot_token: keep", "acct2:", "session: SESS"} {
		if !strings.Contains(s, w) {
			t.Errorf("설정에 %q 없음:\n%s", w, s)
		}
	}
	if st, _ := os.Stat(cfg); st.Mode().Perm() != 0o600 {
		t.Errorf("권한 = %v", st.Mode().Perm())
	}
	if _, _, err := run(t, cfg, "config", "init"); err == nil {
		t.Error("값 없고 비대화형이면 오류여야 한다")
	}
}

func TestUserCommandsNeedLoginAndAPIKeys(t *testing.T) {
	cfg := env(t, "default:\n  api_id: 1\n  api_hash: h\n")
	_, _, err := run(t, cfg, "user", "dialogs")
	if !errors.Is(err, telegram.ErrNotLoggedIn) || cliutil.ExitCode(err) != 3 {
		t.Errorf("세션 없음 → 3: %v", err)
	}
	cfg2 := env(t, "default:\n  session: abc\n")
	_, _, err = run(t, cfg2, "user", "me")
	if err == nil || !strings.Contains(err.Error(), "api id") {
		t.Errorf("api id 없음: %v", err)
	}
}

func TestAuthStatusAndLoginAndLogout(t *testing.T) {
	cfg := env(t, "default:\n  bot_token: b\n")
	out, _, err := run(t, cfg, "--agent", "auth", "status")
	if err != nil {
		t.Fatal(err)
	}
	d := envelope(t, out)["data"].(map[string]any)
	if d["logged_in"] != false || d["bot_token"] != true || d["session"] != false {
		t.Errorf("status = %v", d)
	}
	if strings.Contains(out, `"b"`) {
		t.Error("status가 값을 출력했다")
	}
	cfg2 := env(t, "default:\n  api_id: 1\n  api_hash: h\n")
	if _, _, err := run(t, cfg2, "--agent", "auth", "login"); err == nil || !strings.Contains(err.Error(), "대화형") {
		t.Errorf("agent login: %v", err)
	}
	if _, _, err := run(t, cfg2, "auth", "login"); err == nil || !strings.Contains(err.Error(), "대화형") {
		t.Errorf("비터미널 login: %v", err)
	}
	allow(t, "")
	if _, _, err := run(t, cfg2, "auth", "logout"); !guard.IsNotAllowed(err) {
		t.Errorf("logout은 막혀야: %v", err)
	}
	allow(t, "telegram-cli:\n  - auth logout\n")
	if _, _, err := run(t, cfg2, "auth", "logout"); !errors.Is(err, telegram.ErrNotLoggedIn) {
		t.Errorf("허용돼도 세션 없으면 ErrNotLoggedIn: %v", err)
	}
}

func TestSendFileAndFileDownload(t *testing.T) {
	var gotCT string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotCT = r.Header.Get("Content-Type")
		mu.Unlock()
		switch {
		case strings.HasSuffix(r.URL.Path, "/sendDocument"):
			_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":4,"chat":{"id":1,"type":"private"},"date":1}}`))
		case strings.HasSuffix(r.URL.Path, "/getFile"):
			_, _ = w.Write([]byte(`{"ok":true,"result":{"file_id":"f","file_unique_id":"u","file_path":"docs/a.txt","file_size":4}}`))
		case strings.Contains(r.URL.Path, "/file/bot"):
			_, _ = w.Write([]byte("DATA"))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	cfg := env(t, "default:\n  bot_token: tok\n  base_url: "+srv.URL+"\n")
	src := filepath.Join(t.TempDir(), "a.txt")
	_ = os.WriteFile(src, []byte("hi"), 0o600)
	if _, _, err := run(t, cfg, "--agent", "bot", "send-file", "1", src, "--caption", "c"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	if !strings.HasPrefix(gotCT, "multipart/") {
		t.Errorf("업로드 아님: %s", gotCT)
	}
	mu.Unlock()
	dst := filepath.Join(t.TempDir(), "out.txt")
	if _, _, err := run(t, cfg, "--agent", "bot", "file", "download", "f", "-o", dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "DATA" {
		t.Errorf("내려받은 내용 = %q", b)
	}
	if _, _, err := run(t, cfg, "--agent", "bot", "file", "download", "f", "-o", dst); err == nil {
		t.Error("기존 파일을 덮어쓰면 안 된다")
	}
	if _, _, err := run(t, cfg, "--agent", "bot", "file", "download", "f"); err == nil {
		t.Error("에이전트 모드는 -o가 필요하다")
	}
}

func TestWebhookAndChatCommands(t *testing.T) {
	f := newFakeBot(t, map[string]string{
		"setWebhook":            `true`,
		"getWebhookInfo":        `{"url":"https://x/h","pending_update_count":1}`,
		"getChatMemberCount":    `12`,
		"getChatAdministrators": `[{"status":"creator","user":{"id":1,"username":"boss","first_name":"B"}}]`,
		"getChatMember":         `{"status":"member","user":{"id":9,"first_name":"M"}}`,
		"editMessageText":       `{"message_id":5,"chat":{"id":1,"type":"private"},"date":1,"text":"n"}`,
		"forwardMessage":        `{"message_id":6,"chat":{"id":2,"type":"private"},"date":1}`,
		"pinChatMessage":        `true`,
		"unpinChatMessage":      `true`,
		"sendChatAction":        `true`,
	})
	cfg := env(t, botCfg(f))
	for _, args := range [][]string{
		{"bot", "webhook", "set", "https://x/h", "--secret-token", "s", "--max-connections", "5"},
		{"bot", "webhook", "info"},
		{"bot", "chat", "members-count", "1"},
		{"bot", "chat", "admins", "1"},
		{"bot", "chat", "member", "1", "9"},
		{"bot", "edit", "1", "5", "n"},
		{"bot", "forward", "2", "1", "5"},
		{"bot", "pin", "1", "5"},
		{"bot", "unpin", "1"},
		{"bot", "action", "1", "typing"},
	} {
		if _, _, err := run(t, cfg, append([]string{"--agent"}, args...)...); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
	got := strings.Join(f.methods(), ",")
	want := "setWebhook,getWebhookInfo,getChatMemberCount,getChatAdministrators,getChatMember,editMessageText,forwardMessage,pinChatMessage,unpinChatMessage,sendChatAction"
	if got != want {
		t.Errorf("호출 순서 = %s", got)
	}
	human, _, _ := run(t, cfg, "bot", "chat", "admins", "1")
	if !strings.Contains(human, "boss") || !strings.Contains(human, "USER_ID") {
		t.Errorf("human = %q", human)
	}
	if _, _, err := run(t, cfg, "bot", "edit", "1", "abc", "x"); err == nil {
		t.Error("message id 형식 오류여야 한다")
	}
}
