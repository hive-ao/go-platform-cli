package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/login"
	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin/cloudtest"
)

func root() *cobra.Command {
	r := &cobra.Command{Use: "google-cli", SilenceUsage: true, SilenceErrors: true}
	pf := r.PersistentFlags()
	pf.String("config", "", "")
	pf.String("client-secret-file", "", "")
	pf.String("profile", "", "")
	pf.Bool("json", false, "")
	pf.Bool("yaml", false, "")
	pf.Bool("agent", false, "")
	r.AddCommand(NewCommand())
	return r
}

func exec(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	r := root()
	r.SetOut(&out)
	r.SetErr(io.Discard)
	r.SetArgs(args)
	err := r.Execute()
	return out.String(), err
}

func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("GOOGLE_CLI_HOME", home)
	for _, k := range []string{"GOOGLE_CLI_PROFILE", "GOOGLE_CLI_CLIENT_SECRET_FILE", "GOOGLE_CLI_REFRESH_TOKEN", "GOOGLE_CLI_CONFIG_DATA", "GOOGLE_CLI_AGENT_MODE", "GOOGLE_CLI_OUTPUT"} {
		t.Setenv(k, "")
	}
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "cid")
	t.Setenv("GOOGLE_CLI_CLIENT_SECRET", "csecret")
	// 시험이 실제 하이브 클라우드에 닿지 않게 한다.
	if old := oauthlogin.CloudURL; strings.HasPrefix(old, "https://") {
		t.Cleanup(func() { oauthlogin.CloudURL = old })
		oauthlogin.CloudURL = cloudtest.DeadURL()
	}
	return home
}

// fakeGoogle은 토큰 엔드포인트를 흉내 내고, 브라우저 대신 리다이렉트를 직접 친다.
func fakeGoogle(t *testing.T, refresh string) (scopes *string) {
	t.Helper()
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.PostForm.Get("code") != "the-code" || r.PostForm.Get("code_verifier") == "" || r.PostForm.Get("client_secret") != "csecret" {
			w.WriteHeader(400)
			io.WriteString(w, `{"error":"invalid_grant"}`)
			return
		}
		io.WriteString(w, `{"access_token":"acc","refresh_token":"`+refresh+`","expires_in":3600}`)
	}))
	t.Cleanup(srv.Close)
	orig := loginHook
	t.Cleanup(func() { loginHook = orig })
	loginHook = func(cfg *google.OAuthConfig) login.Options {
		cfg.TokenURL = srv.URL
		return login.Options{OpenBrowser: func(authURL string) error {
			u, _ := url.Parse(authURL)
			q := u.Query()
			got = q.Get("scope")
			if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("access_type") != "offline" || q.Get("client_id") != "cid" {
				t.Errorf("동의 주소: %s", authURL)
			}
			go http.Get(q.Get("redirect_uri") + "?code=the-code&state=" + q.Get("state"))
			return nil
		}}
	}
	return &got
}

func TestLoginSavesRefreshTokenAndStatusSeesIt(t *testing.T) {
	home := isolate(t)
	scope := fakeGoogle(t, "REFRESH-1")

	out, err := exec(t, "--agent", "auth", "login", "--services", "gmail:readonly,drive:file")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "REFRESH-1") {
		t.Fatalf("리프레시 토큰이 출력에 샜다: %s", out)
	}
	if !strings.Contains(*scope, "gmail.readonly") || !strings.Contains(*scope, "drive.file") || strings.Contains(*scope, "chat") || strings.Contains(*scope, "gmail.modify") {
		t.Fatalf("요청한 서비스 범위만 동의를 받아야 한다: %q", *scope)
	}
	info, err := os.Stat(home + "/token.json")
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("토큰 파일: %v %v", err, info)
	}
	b, _ := os.ReadFile(home + "/token.json")
	if !strings.Contains(string(b), "REFRESH-1") {
		t.Fatalf("토큰 파일 내용: %s", b)
	}

	out, err = exec(t, "--agent", "auth", "status")
	var env struct{ Data map[string]any }
	json.Unmarshal([]byte(out), &env)
	if err != nil || env.Data["loggedIn"] != true || env.Data["tokenSource"] != "file" {
		t.Fatalf("status: %v %s", err, out)
	}

	// 프로필은 토큰 파일을 따로 쓴다.
	out, _ = exec(t, "--agent", "auth", "status", "--profile", "work")
	if json.Unmarshal([]byte(out), &env); env.Data["loggedIn"] != false {
		t.Fatalf("다른 프로필은 로그인 안 된 상태여야 한다: %s", out)
	}

	out, err = exec(t, "--agent", "auth", "logout")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(home + "/token.json"); !os.IsNotExist(err) {
		t.Fatalf("logout이 토큰 파일을 지우지 않았다: %v", err)
	}
}

func TestLoginWithConfigDataEnvPrintsTokenInsteadOfSaving(t *testing.T) {
	home := isolate(t)
	fakeGoogle(t, "REFRESH-2")
	t.Setenv("GOOGLE_CLI_CONFIG_DATA", "default:\n  client_id: cid\n  client_secret: csecret\n")

	if _, err := exec(t, "--agent", "auth", "login"); err == nil {
		t.Fatal("설정이 env로 오면 저장할 수 없으니 --print-refresh-token 없이는 거부해야 한다")
	}
	out, err := exec(t, "--agent", "auth", "login", "--print-refresh-token")
	if err != nil {
		t.Fatal(err)
	}
	var env struct{ Data map[string]any }
	json.Unmarshal([]byte(out), &env)
	if env.Data["refreshToken"] != "REFRESH-2" {
		t.Fatalf("토큰을 결과로 내보내야 한다: %s", out)
	}
	if _, err := os.Stat(home + "/token.json"); !os.IsNotExist(err) {
		t.Fatal("env 설정일 때 토큰 파일을 쓰면 안 된다")
	}
}

// 클라이언트가 없으면 하이브 클라우드로 간다. 아직 열리지 않은 서버면 인증 오류다.
func TestLoginWithoutClientBeforeCloudOpensIsAnAuthError(t *testing.T) {
	isolate(t)
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "")
	t.Setenv("GOOGLE_CLI_CLIENT_SECRET", "")
	c := cloudtest.New(t)
	oauthlogin.CloudURL = c.URL + "/missing"
	if _, err := exec(t, "auth", "login"); err == nil || !strings.Contains(err.Error(), "아직 열리지 않았습니다") || cliutil.ExitCode(err) != 2 {
		t.Fatalf("준비 안 됨 안내: %v", err)
	}
}

func TestLoginRejectsUnknownService(t *testing.T) {
	isolate(t)
	if _, err := exec(t, "auth", "login", "--services", "photos"); err == nil {
		t.Fatal("알 수 없는 서비스는 오류")
	}
	if _, err := exec(t, "auth", "login", "--services", "keep:compose"); err == nil {
		t.Fatal("없는 수준은 오류")
	}
}

func TestClientSecretFileSupplementsClientID(t *testing.T) {
	home := isolate(t)
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "")
	t.Setenv("GOOGLE_CLI_CLIENT_SECRET", "")
	os.WriteFile(home+"/client_secret.json", []byte(`{"installed":{"client_id":"file-id","client_secret":"file-secret"}}`), 0o600)
	out, err := exec(t, "--agent", "auth", "status")
	var env struct{ Data map[string]any }
	json.Unmarshal([]byte(out), &env)
	if err != nil || env.Data["clientConfigured"] != true || !strings.HasPrefix(env.Data["clientSource"].(string), "file:") {
		t.Fatalf("status: %v %s", err, out)
	}
	if strings.Contains(out, "file-secret") {
		t.Fatal("클라이언트 비밀이 샜다")
	}
}
