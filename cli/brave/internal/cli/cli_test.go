// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// env는 테스트마다 환경을 비우고 가짜 서버·빈 허용 목록을 건다.
func env(t *testing.T, h http.HandlerFunc) (cfgPath string, srvURL string) {
	t.Helper()
	for _, n := range []string{"BRAVE_CLI_TOKEN", "BRAVE_CLI_CONFIG_DATA", "BRAVE_CLI_COUNTRY", "BRAVE_CLI_AGENT_MODE", "BRAVE_CLI_OUTPUT", "BRAVE_CLI_TIMEOUT"} {
		t.Setenv(n, "")
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	t.Cleanup(guard.SetPathForTest(filepath.Join(t.TempDir(), "allow.yaml")))
	cfgPath = filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("token: tok-123456789\nbase_url: "+srv.URL+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return cfgPath, srv.URL
}

func exec(t *testing.T, cfgPath string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"--config", cfgPath, "--agent"}, args...))
	err := cmd.Execute()
	return compact(out.String()), err
}

// compact는 들여쓴 JSON을 한 줄로 줄여 부분 문자열로 비교하기 쉽게 한다. JSON이 아니면 그대로다.
func compact(s string) string {
	var b bytes.Buffer
	if json.Compact(&b, []byte(s)) != nil {
		return s
	}
	return b.String()
}

type envelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Meta   struct{ Total int }
}

func decode(t *testing.T, s string) envelope {
	t.Helper()
	var e envelope
	if err := json.Unmarshal([]byte(s), &e); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, s)
	}
	return e
}

func TestWeb(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/web/search" || r.Header.Get("X-Subscription-Token") != "tok-123456789" {
			t.Errorf("path=%s token=%q", r.URL.Path, r.Header.Get("X-Subscription-Token"))
		}
		q := r.URL.Query()
		if q.Get("q") != "go lang" || q.Get("count") != "3" || q.Get("spellcheck") != "0" || q.Get("summary") != "1" {
			t.Errorf("query = %v", q)
		}
		_, _ = w.Write([]byte(`{"query":{"original":"go lang"},"web":{"results":[{"title":"Go","url":"https://go.dev"}]},"news":{"results":[{"title":"N","url":"u"}]},"summarizer":{"key":"K"}}`))
	})
	out, err := exec(t, cfg, "web", "go", "lang", "--count", "3", "--spellcheck=false", "--summary")
	if err != nil {
		t.Fatal(err)
	}
	e := decode(t, out)
	if e.Status != "success" || e.Meta.Total != 2 || !strings.Contains(string(e.Data), `"summarizer_key":"K"`) || !strings.Contains(string(e.Data), "https://go.dev") {
		t.Errorf("out = %s", out)
	}
}

func TestSimpleSearches(t *testing.T) {
	cases := []struct {
		args []string
		path string
		body string
		want string
	}{
		{[]string{"news", "x"}, "/news/search", `{"query":{"original":"x"},"results":[{"title":"T","url":"u","source":"S"}]}`, `"source":"S"`},
		{[]string{"images", "x"}, "/images/search", `{"query":{"original":"x"},"results":[{"title":"I","url":"u"}]}`, `"title":"I"`},
		{[]string{"videos", "x"}, "/videos/search", `{"query":{"original":"x"},"results":[{"title":"V","url":"u","duration":"1:00"}]}`, `"duration":"1:00"`},
		{[]string{"suggest", "x"}, "/suggest/search", `{"query":{"original":"x"},"results":[{"query":"xy"}]}`, `"query":"xy"`},
		{[]string{"spellcheck", "x"}, "/spellcheck/search", `{"query":{"original":"x"},"results":[{"query":"fix"}]}`, `"corrected":["fix"]`},
		{[]string{"local", "pois", "a", "b"}, "/local/pois", `{"results":[{"id":"a"}]}`, `"id":"a"`},
		{[]string{"local", "descriptions", "a"}, "/local/descriptions", `{"results":[]}`, `"results":[]`},
		{[]string{"summarize", "--key", "K"}, "/summarizer/search", `{"type":"summarizer","status":"complete","title":"T","summary":[{"type":"token","data":"안녕"},{"type":"token","data":"하세요"}]}`, `"text":"안녕하세요"`},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, "_"), func(t *testing.T) {
			cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path {
					t.Errorf("path = %s, want %s", r.URL.Path, tc.path)
				}
				_, _ = w.Write([]byte(tc.body))
			})
			out, err := exec(t, cfg, tc.args...)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("out = %s, want %s", out, tc.want)
			}
		})
	}
}

func TestSummarizeByQueryUsesKey(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/web/search":
			if r.URL.Query().Get("summary") != "1" {
				t.Errorf("summary not requested")
			}
			_, _ = w.Write([]byte(`{"query":{"original":"q"},"summarizer":{"key":"KK"}}`))
		case "/summarizer/search":
			if r.URL.Query().Get("key") != "KK" {
				t.Errorf("key = %q", r.URL.Query().Get("key"))
			}
			_, _ = w.Write([]byte(`{"type":"summarizer","status":"complete","summary":[{"type":"token","data":"ok"}]}`))
		default:
			t.Errorf("unexpected %s", r.URL.Path)
		}
	})
	out, err := exec(t, cfg, "summarize", "q")
	if err != nil || !strings.Contains(out, `"text":"ok"`) {
		t.Fatalf("out=%s err=%v", out, err)
	}
}

func TestSummarizeNoKey(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"query":{"original":"q"}}`)) })
	if _, err := exec(t, cfg, "summarize", "q"); err == nil || exitCode(err) != 3 {
		t.Fatalf("err = %v", err)
	}
	if _, err := exec(t, cfg, "summarize"); err == nil || exitCode(err) != 3 {
		t.Fatalf("no args err = %v", err)
	}
}

func TestImagesRejectsModerate(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) { t.Error("must not call") })
	if _, err := exec(t, cfg, "images", "x", "--safesearch", "moderate"); err == nil || exitCode(err) != 3 {
		t.Fatalf("err = %v", err)
	}
}

func TestEmptyQuery(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) { t.Error("must not call") })
	if _, err := exec(t, cfg, "web", "  "); err == nil || exitCode(err) != 3 {
		t.Fatalf("err = %v", err)
	}
}

func TestRateLimit429IsQuota(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Reset", "1")
		w.WriteHeader(429)
		_, _ = w.Write([]byte(`{"error":{"code":"RATE_LIMITED","detail":"too many"}}`))
	})
	_, err := exec(t, cfg, "web", "x")
	if err == nil {
		t.Fatal("want error")
	}
	var buf bytes.Buffer
	printAgentError(&buf, err)
	var env struct {
		Error struct{ Code, Message string }
	}
	if jerr := json.Unmarshal(buf.Bytes(), &env); jerr != nil || env.Error.Code != "quota" {
		t.Errorf("envelope = %s", buf.String())
	}
	if !strings.Contains(env.Error.Message, "호출 한도") || exitCode(err) != 5 {
		t.Errorf("message=%q exit=%d", env.Error.Message, exitCode(err))
	}
}

func TestAuthFailureCode(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"error":{"code":"SUBSCRIPTION_TOKEN_INVALID","detail":"bad"}}`))
	})
	_, err := exec(t, cfg, "web", "x")
	if code, ex := classify(err); code != "auth" || ex != 2 {
		t.Errorf("classify = %s %d (%v)", code, ex, err)
	}
}

func TestMissingToken(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) { t.Error("must not call") })
	_ = os.WriteFile(cfg, []byte("timeout: 5\n"), 0o600)
	_, err := exec(t, cfg, "web", "x")
	if err == nil || !strings.Contains(err.Error(), "auth login") || exitCode(err) != 2 {
		t.Fatalf("err = %v", err)
	}
}

func TestEnvTokenWins(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Subscription-Token") != "from-env" {
			t.Errorf("token = %q", r.Header.Get("X-Subscription-Token"))
		}
		_, _ = w.Write([]byte(`{"query":{"original":"x"},"results":[]}`))
	})
	t.Setenv("BRAVE_CLI_TOKEN", "from-env")
	if _, err := exec(t, cfg, "news", "x"); err != nil {
		t.Fatal(err)
	}
}

func TestHumanTable(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"query":{"original":"x"},"web":{"results":[{"title":"Go","url":"https://go.dev","description":"desc"}]}}`))
	})
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--config", cfg, "web", "x"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "TYPE") || !strings.Contains(out.String(), "https://go.dev") {
		t.Errorf("out = %q", out.String())
	}
}

// api: GET은 열려 있고, POST는 허용 목록 없이 서버에 가지 않으며, DELETE는 허용 목록이 있어도 막힌다.
func TestAPICommand(t *testing.T) {
	var methods []string
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	out, err := exec(t, cfg, "api", "web/search", "-f", "q=x")
	if err != nil || !strings.Contains(out, `"ok":true`) {
		t.Fatalf("GET: out=%s err=%v", out, err)
	}
	_, err = exec(t, cfg, "api", "web/search", "-X", "POST", "--input", "-")
	if err == nil || !guard.IsNotAllowed(err) || exitCode(err) != 2 {
		t.Fatalf("POST err = %v", err)
	}
	if code, _ := classify(err); code != "not_allowed" {
		t.Errorf("code = %s", code)
	}
	allow := filepath.Join(t.TempDir(), "allow.yaml")
	if werr := os.WriteFile(allow, []byte("brave-cli:\n  - api POST\n  - api DELETE\n"), 0o600); werr != nil {
		t.Fatal(werr)
	}
	t.Cleanup(guard.SetPathForTest(allow))
	if _, err = exec(t, cfg, "api", "web/search", "-X", "DELETE"); err == nil {
		t.Fatal("DELETE must be blocked even when listed")
	}
	for _, m := range methods {
		if m != "GET" {
			t.Errorf("non-GET reached the server: %v", methods)
		}
	}
}

func TestAuthLoginStatusLogout(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Subscription-Token") == "good-token-1234" {
			_, _ = w.Write([]byte(`{"query":{"original":"brave"}}`))
			return
		}
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"error":{"code":"SUBSCRIPTION_TOKEN_INVALID"}}`))
	})
	_ = os.WriteFile(cfg, []byte("base_url: "+mustBase(t, cfg)+"\n"), 0o600)

	run := func(in string, args ...string) (string, error) {
		var out bytes.Buffer
		cmd := newRootCmd()
		cmd.SetIn(strings.NewReader(in))
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"--config", cfg, "--agent"}, args...))
		err := cmd.Execute()
		return compact(out.String()), err
	}

	if _, err := run("bad-token\n", "auth", "login", "--token-stdin"); err == nil || exitCode(err) != 2 {
		t.Fatalf("bad token should fail with auth: %v", err)
	}
	if b, _ := os.ReadFile(cfg); strings.Contains(string(b), "bad-token") {
		t.Fatal("unverified token was saved")
	}
	out, err := run("good-token-1234\n", "auth", "login", "--token-stdin")
	if err != nil || !strings.Contains(out, `"verified":true`) || strings.Contains(out, "good-token-1234") {
		t.Fatalf("login out=%s err=%v", out, err)
	}
	if st, _ := os.Stat(cfg); st.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", st.Mode().Perm())
	}
	out, err = run("", "auth", "status", "--verify")
	if err != nil || !strings.Contains(out, `"logged_in":true`) || !strings.Contains(out, `"verified":true`) || !strings.Contains(out, `"source":"file"`) || strings.Contains(out, "good-token-1234") {
		t.Fatalf("status out=%s err=%v", out, err)
	}
	out, err = run("", "auth", "logout")
	if err != nil || !strings.Contains(out, `"removed":true`) {
		t.Fatalf("logout out=%s err=%v", out, err)
	}
	out, _ = run("", "auth", "status")
	if !strings.Contains(out, `"logged_in":false`) {
		t.Errorf("after logout: %s", out)
	}
}

func TestLoginRejectsConfigData(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) { t.Error("must not call") })
	t.Setenv("BRAVE_CLI_CONFIG_DATA", "token: x\n")
	_, err := exec(t, cfg, "auth", "login", "--token-stdin")
	if err == nil || exitCode(err) != 2 {
		t.Fatalf("err = %v", err)
	}
}

func TestLoginNeedsTTYOrStdin(t *testing.T) {
	cfg, _ := env(t, func(w http.ResponseWriter, r *http.Request) { t.Error("must not call") })
	if _, err := exec(t, cfg, "auth", "login"); err == nil || exitCode(err) != 3 {
		t.Fatalf("err = %v", err)
	}
}

func TestHelpListsAllCommands(t *testing.T) {
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--help"})
	_ = cmd.Execute()
	for _, c := range []string{"web", "news", "images", "videos", "suggest", "spellcheck", "summarize", "local", "api", "auth"} {
		if !strings.Contains(out.String(), "\n  "+c+" ") {
			t.Errorf("--help에 %s 명령이 없다", c)
		}
	}
}

func mustBase(t *testing.T, cfgPath string) string {
	t.Helper()
	b, _ := os.ReadFile(cfgPath)
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "base_url: "); ok {
			return v
		}
	}
	t.Fatal("no base_url")
	return ""
}
