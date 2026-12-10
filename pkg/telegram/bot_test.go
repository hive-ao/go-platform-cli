// @author Seok Kyun. Choi.
// @since 2026-12-10
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeAPI는 요청 경로(/bot<토큰>/<메서드>)로 갈라 고정 응답을 주는 가짜 봇 API다.
type fakeAPI struct {
	t       *testing.T
	handler map[string]func(r *http.Request) (int, string)
	last    *http.Request
	form    url.Values
	calls   atomic.Int32
}

func newFake(t *testing.T, h map[string]func(r *http.Request) (int, string)) (*fakeAPI, *Bot) {
	f := &fakeAPI{t: t, handler: h}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls.Add(1)
		f.last = r
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			_ = r.ParseMultipartForm(1 << 20)
			f.form = r.MultipartForm.Value
		} else {
			_ = r.ParseForm()
			f.form = r.PostForm
		}
		name := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		fn, ok := f.handler[name]
		if !ok {
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"ok":false,"error_code":404,"description":"Not Found"}`))
			return
		}
		code, body := fn(r)
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	b := NewBot("123:SECRET", 5, WithBaseURL(srv.URL), WithSendInterval(0))
	return f, b
}

func ok(result string) func(*http.Request) (int, string) {
	return func(*http.Request) (int, string) { return 200, `{"ok":true,"result":` + result + `}` }
}

func TestGetMe(t *testing.T) {
	f, b := newFake(t, map[string]func(*http.Request) (int, string){
		"getMe": ok(`{"id":1,"is_bot":true,"first_name":"Hive","username":"hive_bot"}`),
	})
	u, err := b.GetMe(context.Background())
	if err != nil || u.Username != "hive_bot" || !u.IsBot {
		t.Fatalf("GetMe = %+v, %v", u, err)
	}
	if !strings.Contains(f.last.URL.Path, "/bot123:SECRET/getMe") {
		t.Errorf("path = %s", f.last.URL.Path)
	}
}

func TestSendMessageParams(t *testing.T) {
	f, b := newFake(t, map[string]func(*http.Request) (int, string){
		"sendMessage": ok(`{"message_id":7,"chat":{"id":-100,"type":"supergroup"},"date":1,"text":"hi"}`),
	})
	m, err := b.SendMessage(context.Background(), SendMessageParams{ChatID: "-100", Text: "hi", ParseMode: "HTML", ReplyToMessageID: 3, Silent: true})
	if err != nil || m.MessageID != 7 {
		t.Fatalf("SendMessage = %+v, %v", m, err)
	}
	for k, want := range map[string]string{"chat_id": "-100", "text": "hi", "parse_mode": "HTML", "reply_to_message_id": "3", "disable_notification": "true"} {
		if got := f.form.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if _, err := b.SendMessage(context.Background(), SendMessageParams{ChatID: "1"}); err == nil {
		t.Error("빈 text는 오류여야 한다")
	}
}

func TestAPIErrorAndTokenScrub(t *testing.T) {
	_, b := newFake(t, map[string]func(*http.Request) (int, string){
		"getChat": func(*http.Request) (int, string) {
			return 400, `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`
		},
	})
	_, err := b.GetChat(context.Background(), "1")
	var ae *APIError
	if !errors.As(err, &ae) || ae.Code != 400 || !strings.Contains(ae.Description, "chat not found") {
		t.Fatalf("err = %v", err)
	}
	// 연결 실패 오류에 토큰이 나오지 않는다.
	dead := NewBot("123:SECRET", 1, WithBaseURL("http://127.0.0.1:1"))
	_, err = dead.GetMe(context.Background())
	if err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("토큰이 오류에 노출됨: %v", err)
	}
}

func TestFloodWaitRetry(t *testing.T) {
	var n atomic.Int32
	_, b := newFake(t, map[string]func(*http.Request) (int, string){
		"sendMessage": func(*http.Request) (int, string) {
			if n.Add(1) == 1 {
				return 429, `{"ok":false,"error_code":429,"description":"Too Many Requests","parameters":{"retry_after":2}}`
			}
			return 200, `{"ok":true,"result":{"message_id":1,"chat":{"id":1,"type":"private"},"date":1}}`
		},
	})
	var slept time.Duration
	b.sleep = func(_ context.Context, d time.Duration) error { slept += d; return nil }
	if _, err := b.SendMessage(context.Background(), SendMessageParams{ChatID: "1", Text: "x"}); err != nil {
		t.Fatal(err)
	}
	if n.Load() != 2 || slept < 2*time.Second {
		t.Errorf("calls=%d slept=%v", n.Load(), slept)
	}
}

func TestFloodWaitTooLong(t *testing.T) {
	f, b := newFake(t, map[string]func(*http.Request) (int, string){
		"sendMessage": func(*http.Request) (int, string) {
			return 429, `{"ok":false,"error_code":429,"description":"Too Many Requests","parameters":{"retry_after":3600}}`
		},
	})
	b.sleep = func(context.Context, time.Duration) error {
		t.Fatal("너무 긴 대기는 기다리지 않는다")
		return nil
	}
	_, err := b.SendMessage(context.Background(), SendMessageParams{ChatID: "1", Text: "x"})
	var fw *FloodWaitError
	if !errors.As(err, &fw) || fw.Wait != time.Hour || !IsFloodWait(err) {
		t.Fatalf("err = %v", err)
	}
	if f.calls.Load() != 1 {
		t.Errorf("calls = %d", f.calls.Load())
	}
}

func TestSendIntervalPaces(t *testing.T) {
	_, b := newFake(t, map[string]func(*http.Request) (int, string){
		"sendChatAction": ok(`true`),
		"getMe":          ok(`{"id":1}`),
	})
	b.pace.interval = time.Second
	var slept []time.Duration
	b.pace.sleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }
	ctx := context.Background()
	_ = b.SendChatAction(ctx, "1", "typing")
	_ = b.SendChatAction(ctx, "1", "typing")
	_, _ = b.GetMe(ctx) // 조회는 간격을 두지 않는다
	if len(slept) != 1 || slept[0] <= 0 || slept[0] > time.Second {
		t.Errorf("slept = %v", slept)
	}
}

func TestGetUpdatesKeepsRaw(t *testing.T) {
	f, b := newFake(t, map[string]func(*http.Request) (int, string){
		"getUpdates": ok(`[{"update_id":10,"message":{"message_id":1,"chat":{"id":5,"type":"private"},"date":1,"text":"a"}},{"update_id":11,"callback_query":{"id":"x"}}]`),
	})
	ups, err := b.GetUpdates(context.Background(), GetUpdatesParams{Offset: 10, Limit: 5, TimeoutSec: 0, AllowedUpdates: []string{"message"}})
	if err != nil || len(ups) != 2 {
		t.Fatalf("%v %v", ups, err)
	}
	if ups[0].Message == nil || ups[0].Message.Text != "a" || ups[1].Message != nil {
		t.Errorf("ups = %+v", ups)
	}
	out, _ := json.Marshal(ups[1])
	if !bytes.Contains(out, []byte("callback_query")) {
		t.Errorf("원본 JSON이 사라짐: %s", out)
	}
	if f.form.Get("offset") != "10" || f.form.Get("allowed_updates") != `["message"]` {
		t.Errorf("form = %v", f.form)
	}
}

func TestSendFileUploadAndID(t *testing.T) {
	f, b := newFake(t, map[string]func(*http.Request) (int, string){
		"sendDocument": ok(`{"message_id":2,"chat":{"id":1,"type":"private"},"date":1}`),
		"sendPhoto":    ok(`{"message_id":3,"chat":{"id":1,"type":"private"},"date":1}`),
	})
	p := filepath.Join(t.TempDir(), "a.txt")
	_ = os.WriteFile(p, []byte("data"), 0o600)
	if _, err := b.SendFile(context.Background(), SendFileParams{ChatID: "1", Source: p, Caption: "c"}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(f.last.Header.Get("Content-Type"), "multipart/") || f.form.Get("caption") != "c" {
		t.Errorf("upload 아님: %s %v", f.last.Header.Get("Content-Type"), f.form)
	}
	if _, err := b.SendFile(context.Background(), SendFileParams{ChatID: "1", Kind: "photo", Source: "AgACfileid"}); err != nil {
		t.Fatal(err)
	}
	if f.form.Get("photo") != "AgACfileid" {
		t.Errorf("file_id 전달 실패: %v", f.form)
	}
	if _, err := b.SendFile(context.Background(), SendFileParams{ChatID: "1", Source: "/no/such/file"}); err == nil {
		t.Error("없는 로컬 경로는 오류여야 한다")
	}
	if _, err := b.SendFile(context.Background(), SendFileParams{ChatID: "1", Kind: "zip", Source: "x"}); err == nil {
		t.Error("모르는 종류는 오류여야 한다")
	}
}

func TestDownload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/file/bot123:SECRET/photos/a.jpg" {
			w.WriteHeader(404)
			return
		}
		_, _ = w.Write([]byte("PNGDATA"))
	}))
	defer srv.Close()
	b := NewBot("123:SECRET", 5, WithBaseURL(srv.URL))
	var buf bytes.Buffer
	n, err := b.Download(context.Background(), "photos/a.jpg", &buf)
	if err != nil || n != 7 || buf.String() != "PNGDATA" {
		t.Fatalf("%d %q %v", n, buf.String(), err)
	}
	if _, err := b.Download(context.Background(), "nope", &buf); err == nil {
		t.Error("404는 오류여야 한다")
	}
}

func TestWebhookAndChatMethods(t *testing.T) {
	f, b := newFake(t, map[string]func(*http.Request) (int, string){
		"setWebhook":         ok(`true`),
		"getWebhookInfo":     ok(`{"url":"https://x/h","pending_update_count":2,"allowed_updates":["message"]}`),
		"getChatMemberCount": ok(`42`),
		"getChatMember":      ok(`{"status":"member","user":{"id":9}}`),
		"getChat":            ok(`{"id":-1,"type":"group","title":"T"}`),
		"getFile":            ok(`{"file_id":"f","file_unique_id":"u","file_path":"p/a"}`),
		"forwardMessage":     ok(`{"message_id":5,"chat":{"id":2,"type":"private"},"date":1}`),
		"editMessageText":    ok(`{"message_id":5,"chat":{"id":2,"type":"private"},"date":1,"text":"n"}`),
		"pinChatMessage":     ok(`true`),
	})
	ctx := context.Background()
	if err := b.SetWebhook(ctx, SetWebhookParams{URL: "https://x/h", SecretToken: "s", MaxConnections: 10, AllowedUpdates: []string{"message"}}); err != nil {
		t.Fatal(err)
	}
	if f.form.Get("secret_token") != "s" || f.form.Get("max_connections") != "10" {
		t.Errorf("form = %v", f.form)
	}
	wi, err := b.GetWebhookInfo(ctx)
	if err != nil || wi.PendingUpdateCount != 2 {
		t.Fatalf("%+v %v", wi, err)
	}
	if n, err := b.GetChatMemberCount(ctx, "-1"); err != nil || n != 42 {
		t.Fatalf("%d %v", n, err)
	}
	if raw, err := b.GetChatMember(ctx, "-1", 9); err != nil || !strings.Contains(string(raw), "member") || f.form.Get("user_id") != "9" {
		t.Fatalf("%s %v", raw, err)
	}
	if c, err := b.GetChat(ctx, "-1"); err != nil || c.Title != "T" {
		t.Fatalf("%+v %v", c, err)
	}
	if fi, err := b.GetFile(ctx, "f"); err != nil || fi.FilePath != "p/a" {
		t.Fatalf("%+v %v", fi, err)
	}
	if _, err := b.ForwardMessage(ctx, "2", "1", 5, true); err != nil || f.form.Get("from_chat_id") != "1" {
		t.Fatalf("forward: %v %v", err, f.form)
	}
	if m, err := b.EditMessageText(ctx, "2", 5, "n", ""); err != nil || m.Text != "n" {
		t.Fatalf("%+v %v", m, err)
	}
	if err := b.PinChatMessage(ctx, "2", 5, true); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Call(ctx, "get Me", nil); err == nil {
		t.Error("공백 든 메서드 이름은 거절해야 한다")
	}
}
