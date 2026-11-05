// @author Seok Kyun. Choi.
// @since 2026-11-05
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
	"testing"

	api "github.com/hive-ao/go-integrations-sdk/pkg/slack"
)

// rewriteTransport sends every request to the test server, so the real
// SDK client (which always targets slack.com) can run against httptest.
type rewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (t rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.URL.Scheme, r.URL.Host = t.target.Scheme, t.target.Host
	r.Host = t.target.Host
	return t.base.RoundTrip(r)
}

// fakeSlack serves conversations.list/history/replies and users.info with
// canned data and records which API methods were called.
func fakeSlack(t *testing.T) *[]string {
	t.Helper()
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		method := strings.TrimPrefix(r.URL.Path, "/api/")
		calls = append(calls, method)
		w.Header().Set("Content-Type", "application/json")
		switch method {
		case "conversations.list":
			_, _ = w.Write([]byte(`{"ok":true,"channels":[{"id":"C111111111","name":"dev-team"},{"id":"C222222222","name":"dev"}]}`))
		case "conversations.history":
			if r.Form.Get("channel") != "C222222222" {
				t.Errorf("history channel = %q", r.Form.Get("channel"))
			}
			_, _ = w.Write([]byte(`{"ok":true,"has_more":false,"messages":[
				{"ts":"300.0","user":"U1","text":"배포 끝"},
				{"ts":"200.0","user":"U1","text":"배포 시작합니다 <@U2>","reply_count":4,"latest_reply":"250.0","thread_ts":"200.0"},
				{"ts":"100.0","user":"U2","text":"점심","reply_count":1,"latest_reply":"110.0","thread_ts":"100.0"}]}`))
		case "conversations.replies":
			_, _ = w.Write([]byte(`{"ok":true,"has_more":false,"messages":[
				{"ts":"200.0","user":"U1","text":"배포 시작합니다","reply_count":4,"thread_ts":"200.0"},
				{"ts":"210.0","user":"U2","text":"r1","thread_ts":"200.0"},
				{"ts":"220.0","user":"U2","text":"r2","thread_ts":"200.0"},
				{"ts":"230.0","user":"U1","text":"r3","thread_ts":"200.0"},
				{"ts":"250.0","user":"U2","text":"r4","thread_ts":"200.0"}]}`))
		case "users.info":
			name := map[string]string{"U1": "Alice", "U2": "Bob"}[r.Form.Get("user")]
			_, _ = w.Write([]byte(`{"ok":true,"user":{"id":"` + r.Form.Get("user") + `","name":"x","real_name":"` + name + `"}}`))
		default:
			t.Errorf("unexpected Slack method %q", method)
			_, _ = w.Write([]byte(`{"ok":false,"error":"unknown_method"}`))
		}
	}))
	t.Cleanup(srv.Close)

	target, _ := url.Parse(srv.URL)
	prev := http.DefaultTransport
	http.DefaultTransport = rewriteTransport{target: target, base: prev}
	t.Cleanup(func() { http.DefaultTransport = prev })
	return &calls
}

func runSlack(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	t.Setenv("SLACK_CLI_PROFILE", "")
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfgPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(append([]string{"--config", cfgPath, "--bot-token", "xoxb-test"}, args...))
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

type messageRow struct {
	Timestamp   string `json:"timestamp"`
	UserName    string `json:"user_name"`
	Text        string `json:"text"`
	ReplyCount  int    `json:"reply_count"`
	LatestReply string `json:"latest_reply"`
	Truncated   bool   `json:"truncated"`
}

type envelope struct {
	Status string       `json:"status"`
	Data   []messageRow `json:"data"`
	Meta   *struct {
		Total     int  `json:"total"`
		Truncated bool `json:"truncated"`
	} `json:"meta"`
}

func decode(t *testing.T, out string) envelope {
	t.Helper()
	var env envelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("decode %q: %v", out, err)
	}
	return env
}

func TestMessageList_ChannelNameThreadsOnlyQueryMaxChars(t *testing.T) {
	fakeSlack(t)

	out, _, err := runSlack(t, "message", "list", "#dev", "--agent",
		"--threads-only", "--query", "배포", "--max-chars", "6")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	env := decode(t, out)
	if env.Status != "success" || len(env.Data) != 1 {
		t.Fatalf("env = %+v", env)
	}
	m := env.Data[0]
	if m.Timestamp != "200.0" || m.ReplyCount != 4 || m.LatestReply != "250.0" || m.UserName != "Alice" {
		t.Errorf("row = %+v", m)
	}
	if m.Text != "배포 시작합…" || !m.Truncated {
		t.Errorf("text = %q truncated = %v", m.Text, m.Truncated)
	}
}

func TestMessageList_MentionsResolvedAndUserNamesOff(t *testing.T) {
	fakeSlack(t)

	out, _, err := runSlack(t, "message", "list", "C222222222", "--agent", "--limit", "2")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	env := decode(t, out)
	if len(env.Data) != 2 || env.Data[1].Text != "배포 시작합니다 @Bob" {
		t.Fatalf("data = %+v", env.Data)
	}

	calls := fakeSlack(t)
	out, _, err = runSlack(t, "message", "list", "C222222222", "--agent", "--user-names=false")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	for _, c := range *calls {
		if c == "users.info" || c == "conversations.list" {
			t.Errorf("unexpected call %q with an ID and --user-names=false", c)
		}
	}
	if env := decode(t, out); env.Data[1].UserName != "" {
		t.Errorf("user_name set with --user-names=false: %+v", env.Data[1])
	}
}

func TestThreadView_LatestRepliesWithMeta(t *testing.T) {
	fakeSlack(t)

	out, stderr, err := runSlack(t, "thread", "view", "dev", "200.0", "--agent", "--limit", "2")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	env := decode(t, out)
	if len(env.Data) != 3 || env.Data[0].Text != "배포 시작합니다" || env.Data[1].Text != "r3" || env.Data[2].Text != "r4" {
		t.Fatalf("data = %+v", env.Data)
	}
	if env.Meta == nil || env.Meta.Total != 4 || !env.Meta.Truncated {
		t.Errorf("meta = %+v", env.Meta)
	}
	if stderr != "" {
		t.Errorf("agent mode wrote a human hint to stderr: %q", stderr)
	}
}

func TestThreadView_HumanHintOnStderr(t *testing.T) {
	fakeSlack(t)

	out, stderr, err := runSlack(t, "thread", "view", "dev", "200.0", "--json", "--limit", "1")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !strings.Contains(stderr, "답글 4개 중 최근 1개만") {
		t.Errorf("stderr = %q", stderr)
	}
	if strings.Contains(out, "답글 4개") {
		t.Errorf("hint leaked into stdout: %q", out)
	}
}

func TestChannelNotFound_ListsCandidates(t *testing.T) {
	fakeSlack(t)

	_, _, err := runSlack(t, "channel", "view", "#tea", "--agent")
	if !errors.Is(err, api.ErrChannelNotFound) || !strings.Contains(err.Error(), "dev-team") {
		t.Errorf("err = %v", err)
	}
}
