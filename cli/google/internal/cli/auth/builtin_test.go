package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/login"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/tokenstore"
	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin/cloudtest"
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

// newCloud는 구글 범위를 돌려주는 가짜 하이브 클라우드와 그 동의 주소를 여는 브라우저다.
func newCloud(t *testing.T) *cloudtest.Cloud {
	t.Helper()
	c := cloudtest.New(t)
	c.Enabled = []string{"gmail", "calendar", "chat", "drive"}
	c.Scopes = func(services map[string]string) []string {
		p := map[google.Service]google.Level{}
		for s, l := range services {
			p[google.Service(s)] = google.Level(l)
		}
		out, err := google.ScopesFor(p)
		if err != nil {
			t.Error(err)
		}
		return out
	}
	orig := loginHook
	t.Cleanup(func() { loginHook = orig })
	loginHook = func(*google.OAuthConfig) login.Options {
		return login.Options{OpenBrowser: func(u string) error {
			go func() {
				if res, err := http.Get(u); err == nil {
					res.Body.Close()
				}
			}()
			return nil
		}}
	}
	return c
}

// noGoogle은 구글의 토큰 주소를 직접 부르면 시험을 실패시킨다.
func noGoogle(t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("구글 토큰 주소를 직접 불렀다")
		w.WriteHeader(500)
	}))
	t.Cleanup(srv.Close)
	orig := cliutil.TokenURL
	t.Cleanup(func() { cliutil.TokenURL = orig })
	cliutil.TokenURL = srv.URL
}

// callAPI는 지금 설정의 TokenSource로 API를 한 번 부르고 보낸 접근 토큰을 돌려준다.
func callAPI(t *testing.T, profile string) (string, error) {
	t.Helper()
	var bearer string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bearer = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		io.WriteString(w, `{}`)
	}))
	defer api.Close()
	t.Setenv("GOOGLE_CLI_PROFILE", profile)
	defer t.Setenv("GOOGLE_CLI_PROFILE", "")
	cfg, err := config.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	src, err := cliutil.TokenSource(cfg)
	if err != nil {
		return "", err
	}
	c, err := google.NewClient(google.Options{Tokens: src, BaseURL: map[google.API]string{google.Calendar: api.URL + "/"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Raw(context.Background(), google.Calendar, "GET", "users/me/calendarList", nil, nil)
	return bearer, err
}

// expire는 토큰 파일의 접근 토큰을 만료시킨다.
func expire(t *testing.T, path string) {
	t.Helper()
	f := tokenstore.File{Path: path}
	st, err := f.Load()
	if err != nil {
		t.Fatal(err)
	}
	st.Expiry = time.Now().Add(-time.Hour)
	if err := f.Save(st); err != nil {
		t.Fatal(err)
	}
}

func noCloudSecrets(t *testing.T, c *cloudtest.Cloud, texts ...string) {
	t.Helper()
	secrets := c.Secrets()
	for _, body := range c.Requests("take") {
		secrets = append(secrets, body["code_verifier"].(string))
	}
	for _, s := range texts {
		for _, sec := range secrets {
			if strings.Contains(s, sec) {
				t.Fatalf("비밀 %q이(가) 출력에 있다: %s", sec, s)
			}
		}
	}
	for _, body := range c.Requests("") {
		if _, ok := body["client_secret"]; ok {
			t.Fatalf("client_secret을 보냈다: %v", body)
		}
	}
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

func TestCloudLoginRefreshAndCall(t *testing.T) {
	home := noUserClient(t)
	noGoogle(t)
	c := newCloud(t)

	out, errText, err := execAll(t, "--agent", "auth", "login", "--timeout", "10s")
	if err != nil {
		t.Fatal(err)
	}
	noCloudSecrets(t, c, out, errText)
	if got := c.Requests("start")[0]["services"]; len(got.(map[string]any)) != 1 || got.(map[string]any)["calendar"] != "write" {
		t.Fatalf("고르지 않으면 calendar:write만: %v", got)
	}
	if d := data(t, out); d["clientSource"] != "builtin" || d["tokenSource"] != "file" || d["missingScopes"] != nil {
		t.Fatalf("login 결과: %s", out)
	}
	first, err := callAPI(t, "")
	if err != nil || first != "cloud-at-1-alice" || len(c.Requests("refresh")) != 0 {
		t.Fatalf("저장한 접근 토큰을 쓴다: %q %v", first, err)
	}

	expire(t, home+"/token.json")
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			cfg, err := config.Load(nil)
			if err != nil {
				t.Error(err)
				return
			}
			src, err := cliutil.TokenSource(cfg)
			if err != nil {
				t.Error(err)
				return
			}
			if tok, err := src.Token(context.Background()); err != nil || tok.AccessToken != "cloud-at-2-alice" {
				t.Errorf("%v %v", tok, err)
			}
		})
	}
	wg.Wait()
	if n := len(c.Requests("refresh")); n != 1 {
		t.Fatalf("동시에 불러도 갱신은 한 번: %d", n)
	}

	// 사용자 클라이언트가 나중에 생겨도 발급한 길(클라우드)로 갱신한다.
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "cid")
	t.Setenv("GOOGLE_CLI_CLIENT_SECRET", "csecret")
	if _, _, err := execAll(t, "auth", "status", "--verify"); err != nil {
		t.Fatal(err)
	}
	if n := len(c.Requests("refresh")); n != 2 {
		t.Fatalf("--verify는 클라우드로 갱신해 본다: %d", n)
	}

	out, _, err = execAll(t, "--agent", "auth", "export")
	d := data(t, out)
	if err != nil || d["refresh_token"] != "cloud-rt-1-alice" || d["builtin_client"] != true {
		t.Fatalf("export: %v %s", err, out)
	}

	// 내보낸 값만 설정 내용 환경 변수에 넣고 빈 홈에서 API 명령이 된다.
	empty := noUserClient(t)
	t.Setenv("GOOGLE_CLI_CONFIG_DATA", "default:\n  builtin_client: true\n  refresh_token: cloud-rt-1-alice\n")
	if got, err := callAPI(t, ""); err != nil || got != "cloud-at-4-alice" && got != "cloud-at-3-alice" {
		t.Fatalf("%q %v", got, err)
	}
	if entries, _ := os.ReadDir(empty); len(entries) != 0 {
		t.Fatalf("홈에 파일이 생겼다: %v", entries)
	}
}

func TestCloudTwoProfilesTwoAccounts(t *testing.T) {
	noUserClient(t)
	noGoogle(t)
	c := newCloud(t)
	for profile, account := range map[string]string{"work": "bob", "home": "carol"} {
		c.Account = account
		if _, _, err := execAll(t, "auth", "login", "--profile", profile, "--timeout", "10s"); err != nil {
			t.Fatal(err)
		}
	}
	for profile, account := range map[string]string{"work": "bob", "home": "carol"} {
		got, err := callAPI(t, profile)
		if err != nil || cloudtest.Account(got) != account {
			t.Errorf("%s: %q %v", profile, got, err)
		}
	}
}

func TestCloudAddingServiceKeepsGrantAndReportsMissing(t *testing.T) {
	noUserClient(t)
	c := newCloud(t)
	if _, _, err := execAll(t, "auth", "login", "--services", "gmail:readonly", "--timeout", "10s"); err != nil {
		t.Fatal(err)
	}
	drive, _ := google.ScopesFor(map[google.Service]google.Level{google.SvcDrive: google.LevelFile})
	c.Drop = drive
	out, errText, err := execAll(t, "--agent", "auth", "login", "--services", "drive:file,calendar", "--timeout", "10s")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Requests("start")[1]["services"].(map[string]any); got["gmail"] != nil {
		t.Fatalf("고른 서비스만 요청한다: %v", got)
	}
	d := data(t, out)
	if granted := fmt.Sprint(d["grantedScopes"]); !strings.Contains(granted, "gmail.readonly") || !strings.Contains(granted, "auth/calendar") {
		t.Fatalf("기존 권한이 남는다: %v", granted)
	}
	if missing := fmt.Sprint(d["missingScopes"]); !strings.Contains(missing, "drive.file") || !strings.Contains(errText, "drive.file") {
		t.Fatalf("빠진 범위: %v %s", missing, errText)
	}
	out, _, err = execAll(t, "--agent", "auth", "status")
	if err != nil || !strings.Contains(fmt.Sprint(data(t, out)["missingScopes"]), "drive.file") {
		t.Fatalf("status: %v %s", err, out)
	}
}

func TestCloudRefreshErrors(t *testing.T) {
	home := noUserClient(t)
	c := newCloud(t)
	if _, _, err := execAll(t, "auth", "login", "--timeout", "10s"); err != nil {
		t.Fatal(err)
	}
	expire(t, home+"/token.json")
	before, _ := os.ReadFile(home + "/token.json")
	for _, tc := range []struct {
		status, exit int
		code, text   string
	}{
		{400, 2, "invalid_grant", "다시 로그인"},
		{503, 6, "google_unavailable", "나중에"},
		{502, 6, "google_rejected", "나중에"},
		{429, 5, "rate_limited", "1분 뒤"},
	} {
		c.FailStatus, c.FailCode = tc.status, tc.code
		_, err := callAPI(t, "")
		if err == nil || cliutil.ExitCode(err) != tc.exit || !strings.Contains(err.Error(), tc.text) || strings.Contains(err.Error(), "cloud-rt") {
			t.Errorf("%s: exit %d, %v", tc.code, cliutil.ExitCode(err), err)
		}
	}
	oauthlogin.CloudURL = cloudtest.DeadURL()
	if _, err := callAPI(t, ""); err == nil || cliutil.ExitCode(err) != 6 {
		t.Errorf("닿지 않음: %v", err)
	}
	if after, _ := os.ReadFile(home + "/token.json"); string(after) != string(before) {
		t.Errorf("장애에 토큰이 바뀌었다: %s", after)
	}
}

func TestCloudRotatedConfigTokenIsKept(t *testing.T) {
	home := noUserClient(t)
	c := newCloud(t)
	c.Rotate = true
	setConfig(t, home, "default:\n  builtin_client: true\n  refresh_token: cloud-rt-0-dan\n", false)
	if _, err := callAPI(t, ""); err != nil {
		t.Fatal(err)
	}
	out, _, err := execAll(t, "--agent", "auth", "export")
	if err != nil || data(t, out)["refresh_token"] != "cloud-rt-1-dan" {
		t.Fatalf("%v %s", err, out)
	}
}

// 클라우드로 받지 않은 토큰은 사용자 클라이언트가 없어도 클라우드로 보내지 않는다.
func TestForeignTokenIsNotSentToCloud(t *testing.T) {
	noUserClient(t)
	c := newCloud(t)
	t.Setenv("GOOGLE_CLI_REFRESH_TOKEN", "own-client-token")
	if _, err := callAPI(t, ""); err == nil || cliutil.ExitCode(err) != 2 {
		t.Fatalf("%v", err)
	}
	if len(c.Requests("")) != 0 {
		t.Fatalf("%v", c.Requests(""))
	}
}

func TestUserClientWinsOverCloud(t *testing.T) {
	isolate(t)
	f := newOAuthFake(t)
	if _, _, err := execAll(t, "--agent", "auth", "login"); err != nil {
		t.Fatal(err)
	}
	if f.authQuery.Get("client_id") != "cid" || f.forms[0].Get("client_secret") != "csecret" || !strings.Contains(f.authQuery.Get("scope"), "gmail.modify") {
		t.Fatalf("사용자 클라이언트와 전부 write: %v", f.authQuery)
	}
	c := newCloud(t)
	if _, _, err := execAll(t, "--agent", "auth", "login", "--builtin-client", "--timeout", "10s"); err != nil {
		t.Fatal(err)
	}
	if len(c.Requests("take")) != 1 || len(f.forms) != 1 {
		t.Fatalf("--builtin-client는 클라우드로: %v", c.Requests(""))
	}
}

func TestCloudRefusesKeepAndDisabledService(t *testing.T) {
	noUserClient(t)
	c := newCloud(t)
	_, _, err := execAll(t, "auth", "login", "--services", "keep")
	if err == nil || cliutil.ExitCode(err) != 3 || len(c.Requests("")) != 0 {
		t.Fatalf("keep: %v", err)
	}
	c.Enabled = []string{"calendar"}
	_, _, err = execAll(t, "auth", "login", "--services", "drive")
	if err == nil || cliutil.ExitCode(err) != 3 || !strings.Contains(err.Error(), "readyServices") {
		t.Fatalf("꺼진 서비스: %v", err)
	}
}

func TestBuiltinReportsReadiness(t *testing.T) {
	noUserClient(t)
	c := newCloud(t)
	check := func(ready bool, services, reason string) {
		t.Helper()
		out, _, err := execAll(t, "--agent", "auth", "builtin")
		if err != nil {
			t.Fatal(err)
		}
		d := data(t, out)
		got, _ := d["notReadyReason"].(string)
		if d["builtinClientReady"] != ready || fmt.Sprint(d["readyServices"]) != services || got != reason {
			t.Errorf("%s", out)
		}
	}
	c.Enabled = []string{"drive", "gmail", "youtube"}
	check(true, "[gmail drive]", "")
	c.Enabled = nil
	check(false, "[]", "preparing")
	oauthlogin.CloudURL = c.URL + "/missing" // 끝점이 아직 없는 서버
	check(false, "[]", "preparing")
	oauthlogin.CloudURL = cloudtest.DeadURL()
	check(false, "[]", "unreachable")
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
