package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/login"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

type oauthFake struct {
	authQuery url.Values
	forms     []url.Values
	opened    int
	calls     int
}

// newOAuthFake는 토큰 엔드포인트와 브라우저를 흉내 낸다. REJECTED 리프레시 토큰은 거절한다.
func newOAuthFake(t *testing.T) *oauthFake {
	t.Helper()
	f := &oauthFake{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		f.calls++
		f.forms = append(f.forms, r.PostForm)
		if r.PostForm.Get("refresh_token") == "REJECTED" {
			w.WriteHeader(400)
			io.WriteString(w, `{"error":"invalid_grant"}`)
			return
		}
		io.WriteString(w, `{"access_token":"ACCESS-1","refresh_token":"REFRESH-1","expires_in":3600}`)
	}))
	t.Cleanup(srv.Close)
	origHook, origURL := loginHook, cliutil.TokenURL
	t.Cleanup(func() { loginHook, cliutil.TokenURL = origHook, origURL })
	cliutil.TokenURL = srv.URL
	loginHook = func(cfg *google.OAuthConfig) login.Options {
		cfg.TokenURL = srv.URL
		return login.Options{OpenBrowser: func(authURL string) error {
			f.opened++
			u, _ := url.Parse(authURL)
			f.authQuery = u.Query()
			go http.Get(f.authQuery.Get("redirect_uri") + "?code=CODE-1&state=" + f.authQuery.Get("state"))
			return nil
		}}
	}
	return f
}

func builtinID(t *testing.T, id string) {
	t.Helper()
	orig := config.BuiltinClientID
	t.Cleanup(func() { config.BuiltinClientID = orig })
	config.BuiltinClientID = id
}

func noUserClient(t *testing.T) string {
	home := isolate(t)
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "")
	t.Setenv("GOOGLE_CLI_CLIENT_SECRET", "")
	t.Setenv("GOOGLE_CLI_BUILTIN_CLIENT", "")
	return home
}

func execAll(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errb bytes.Buffer
	r := root()
	r.SetOut(&out)
	r.SetErr(&errb)
	r.SetArgs(args)
	err = r.Execute()
	return out.String(), errb.String(), err
}

func data(t *testing.T, out string) map[string]any {
	t.Helper()
	var env struct{ Data map[string]any }
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return env.Data
}

func noSecrets(t *testing.T, f *oauthFake, texts ...string) {
	t.Helper()
	secrets := []string{"ACCESS-1", "REFRESH-1", "CODE-1"}
	for _, form := range f.forms {
		if v := form.Get("code_verifier"); v != "" {
			secrets = append(secrets, v)
		}
	}
	for _, s := range texts {
		for _, sec := range secrets {
			if strings.Contains(s, sec) {
				t.Fatalf("비밀 %q이(가) 출력에 있다: %s", sec, s)
			}
		}
	}
}

func TestBuiltinClientNotReady(t *testing.T) {
	noUserClient(t)
	builtinID(t, "")
	f := newOAuthFake(t)

	out, _, err := execAll(t, "--agent", "auth", "status")
	if err != nil || data(t, out)["builtinClientReady"] != false || data(t, out)["clientSource"] != nil {
		t.Fatalf("status: %v %s", err, out)
	}
	_, _, err = execAll(t, "auth", "login", "--builtin-client")
	if err == nil || cliutil.ExitCode(err) != 3 {
		t.Fatalf("내장 id가 없으면 입력 오류: %v", err)
	}
	_, _, err = execAll(t, "auth", "login")
	if err == nil || cliutil.ExitCode(err) != 2 || !strings.Contains(err.Error(), "OAuth 클라이언트가 설정되지 않았습니다") {
		t.Fatalf("지금 오류 그대로: %v", err)
	}
	if f.opened+f.calls != 0 {
		t.Fatal("네트워크를 쓰면 안 된다")
	}
}

func TestBuiltinLoginExportAndReuseWithoutDisk(t *testing.T) {
	home := noUserClient(t)
	builtinID(t, "BUILTIN")
	f := newOAuthFake(t)

	out, errText, err := execAll(t, "--agent", "auth", "login")
	if err != nil {
		t.Fatal(err)
	}
	noSecrets(t, f, out, errText)
	q, form := f.authQuery, f.forms[0]
	sum := sha256.Sum256([]byte(form.Get("code_verifier")))
	if q.Get("client_id") != "BUILTIN" || q.Get("code_challenge_method") != "S256" ||
		q.Get("code_challenge") != base64.RawURLEncoding.EncodeToString(sum[:]) {
		t.Fatalf("인가 주소: %v", q)
	}
	if q.Get("scope") != "https://www.googleapis.com/auth/calendar" {
		t.Fatalf("내장 기본 범위는 캘린더만: %q", q.Get("scope"))
	}
	if form.Has("client_secret") || form.Get("client_id") != "BUILTIN" {
		t.Fatalf("교환 요청: %v", form)
	}
	if d := data(t, out); d["clientSource"] != "builtin" || d["tokenSource"] != "file" || d["builtinClientReady"] != true {
		t.Fatalf("login 결과: %s", out)
	}
	if b, _ := os.ReadFile(home + "/token.json"); !strings.Contains(string(b), `"builtin_client": true`) {
		t.Fatalf("토큰 파일: %s", b)
	}

	out, _, err = execAll(t, "--agent", "auth", "export")
	d := data(t, out)
	if err != nil || d["refresh_token"] != "REFRESH-1" || d["builtin_client"] != true || len(d["fingerprint"].(string)) != 12 {
		t.Fatalf("export: %v %s", err, out)
	}

	// 사용자 클라이언트가 나중에 생겨도 파일 토큰은 발급한 내장 클라이언트로 갱신한다.
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "cid")
	t.Setenv("GOOGLE_CLI_CLIENT_SECRET", "csecret")
	if _, _, err := execAll(t, "auth", "status", "--verify"); err != nil {
		t.Fatal(err)
	}
	if last := f.forms[len(f.forms)-1]; last.Get("client_id") != "BUILTIN" || last.Has("client_secret") {
		t.Fatalf("갱신 요청: %v", last)
	}

	// 내보낸 값만 설정 내용 환경 변수에 넣고 빈 홈에서 API 명령이 된다.
	empty := noUserClient(t)
	t.Setenv("GOOGLE_CLI_CONFIG_DATA", "default:\n  builtin_client: true\n  refresh_token: REFRESH-1\n")
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ACCESS-1" {
			w.WriteHeader(401)
			return
		}
		io.WriteString(w, `{}`)
	}))
	t.Cleanup(api.Close)
	cfg, err := config.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	src, err := cliutil.TokenSource(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c, err := google.NewClient(google.Options{Tokens: src, BaseURL: map[google.API]string{google.Calendar: api.URL + "/"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Raw(context.Background(), google.Calendar, "GET", "users/me/calendarList", nil, nil); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(empty); len(entries) != 0 {
		t.Fatalf("홈에 파일이 생겼다: %v", entries)
	}
}

func TestUserClientWinsOverBuiltin(t *testing.T) {
	isolate(t)
	builtinID(t, "BUILTIN")
	f := newOAuthFake(t)

	if _, _, err := execAll(t, "--agent", "auth", "login"); err != nil {
		t.Fatal(err)
	}
	if f.authQuery.Get("client_id") != "cid" || f.forms[0].Get("client_secret") != "csecret" || !strings.Contains(f.authQuery.Get("scope"), "gmail.modify") {
		t.Fatalf("사용자 클라이언트와 전부 write: %v", f.authQuery)
	}
	if _, _, err := execAll(t, "--agent", "auth", "login", "--builtin-client"); err != nil {
		t.Fatal(err)
	}
	if last := f.forms[len(f.forms)-1]; f.authQuery.Get("client_id") != "BUILTIN" || last.Has("client_secret") {
		t.Fatalf("--builtin-client: %v", f.authQuery)
	}
}

func TestBuiltinRefusesOtherServicesBeforeNetwork(t *testing.T) {
	noUserClient(t)
	builtinID(t, "BUILTIN")
	f := newOAuthFake(t)
	for _, services := range []string{"gmail", "drive:file", "calendar,drive"} {
		_, _, err := execAll(t, "auth", "login", "--services", services)
		if err == nil || cliutil.ExitCode(err) != 3 {
			t.Fatalf("%s: %v", services, err)
		}
	}
	if f.opened+f.calls != 0 {
		t.Fatal("네트워크를 쓰면 안 된다")
	}
}

func TestVerifyFailsOnRejectedToken(t *testing.T) {
	isolate(t)
	newOAuthFake(t)
	t.Setenv("GOOGLE_CLI_REFRESH_TOKEN", "REJECTED")
	_, errText, err := execAll(t, "auth", "status", "--verify")
	if err == nil || cliutil.ExitCode(err) != 2 || strings.Contains(err.Error()+errText, "REJECTED") {
		t.Fatalf("%v %s", err, errText)
	}
}

func TestExportWithoutTokenIsAuthError(t *testing.T) {
	isolate(t)
	if _, _, err := execAll(t, "auth", "export"); err == nil || cliutil.ExitCode(err) != 2 {
		t.Fatalf("%v", err)
	}
}
