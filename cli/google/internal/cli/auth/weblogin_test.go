// @author Seok Kyun. Choi.
// @since 2026-12-31
package auth

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/login"
	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin/cloudtest"
)

const returnTo = "https://hive.example/oauth/return?s=1&t=2"

func webLogin(t *testing.T, args ...string) (string, *cloudtest.Phone, error) {
	t.Helper()
	var out bytes.Buffer
	phone := cloudtest.NewPhone(t)
	cmd := root()
	cmd.SetOut(&out)
	cmd.SetErr(phone)
	cmd.SetArgs(append([]string{"auth", "login", "--timeout", "10s"}, args...))
	err := cmd.ExecuteContext(t.Context())
	return out.String(), phone, err
}

func TestLoginReturnTo(t *testing.T) {
	noUserClient(t)
	noGoogle(t)
	c := newCloud(t)
	loginHook = func(*google.OAuthConfig) login.Options {
		return login.Options{OpenBrowser: func(u string) error {
			t.Error("브라우저를 열었다", u)
			return nil
		}}
	}

	out, phone, err := webLogin(t, "--return-to", returnTo, "--json")
	if err != nil {
		t.Fatal(err, phone.String())
	}
	got := phone.Result()
	if start := c.Requests("start"); len(start) != 1 || start[0]["return_to"] != returnTo {
		t.Fatalf("start = %v", start)
	}
	if len(got.Line) != 3 || got.Line["login_id"] != "login-1" || got.Line["login_url"] == "" || !strings.HasPrefix(got.Line["callback"], "http://127.0.0.1:") {
		t.Fatalf("web_login = %v", got.Line)
	}
	if got.WrongStatus != http.StatusNotFound || got.Landed.Host != "hive.example" || got.Landed.Query().Get("s") != "1" || got.Landed.Query().Get("t") != "2" {
		t.Fatalf("wrong=%d landed=%v", got.WrongStatus, got.Landed)
	}
	take := c.Requests("take")
	if len(take) != 1 || take[0]["ticket"] != got.Landed.Query().Get("ticket") || !strings.Contains(out, `"file"`) {
		t.Fatalf("take = %v out = %s", take, out)
	}
	// 알리는 줄 말고는 주소 안내가 없다.
	if strings.Contains(phone.String(), "브라우저에서") {
		t.Errorf("stderr = %s", phone.String())
	}
	secrets := []string{"secret-login-1", "ticket-login-1", "cloud-at-", "cloud-rt-", take[0]["code_verifier"].(string)}
	for _, s := range secrets {
		if strings.Contains(out+phone.String(), s) {
			t.Errorf("output leaks %s: %s %s", s, out, phone.String())
		}
	}

	c.Deny = true
	if _, phone, err := webLogin(t, "--return-to", returnTo, "--no-browser"); err == nil || !strings.Contains(err.Error(), "거부") || phone.Result().Line["login_id"] == "" {
		t.Errorf("denied: %v %s", err, phone.String())
	}

	c.RejectWebReturn = true
	_, phone, err = webLogin(t, "--return-to", returnTo)
	if err == nil || cliutil.ExitCode(err) != 3 || !strings.Contains(phone.String(), `{"web_login":{"error":"unsupported"}}`+"\n") {
		t.Errorf("old cloud: %v %s", err, phone.String())
	}

	starts := len(c.Requests(""))
	for _, bad := range []string{"http://hive.example/cb", "https://u:p@hive.example/cb", "https://hive.example/cb#f", ""} {
		if _, phone, err := webLogin(t, "--return-to", bad); err == nil || cliutil.ExitCode(err) != 3 || phone.Result().Line != nil {
			t.Errorf("%q: %v", bad, err)
		}
	}
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "cid")
	t.Setenv("GOOGLE_CLI_CLIENT_SECRET", "csecret")
	if _, phone, err := webLogin(t, "--return-to", returnTo); err == nil || cliutil.ExitCode(err) != 3 || phone.Result().Line != nil {
		t.Errorf("own client: %v %s", err, phone.String())
	}
	if len(c.Requests("")) != starts {
		t.Errorf("인자 오류가 클라우드에 요청했다: %v", c.Requests("")[starts:])
	}

	out, _, err = execAll(t, "auth", "builtin", "--json")
	if err != nil || !strings.Contains(out, `"webReturn": true`) && !strings.Contains(out, `"webReturn":true`) {
		t.Errorf("builtin = %s %v", out, err)
	}
}
