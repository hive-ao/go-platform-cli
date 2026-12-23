// @author Seok Kyun. Choi.
// @since 2026-12-22
package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin/cloudtest"
)

type redirect struct {
	to   *url.URL
	next http.RoundTripper
}

func (r redirect) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.HasPrefix(req.URL.Host, "127.0.0.1") {
		return r.next.RoundTrip(req)
	}
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host, req.Host = r.to.Scheme, r.to.Host, ""
	return r.next.RoundTrip(req)
}

// browser follows the consent address printed on stderr and keeps its scope.
type browser struct {
	cloud string
	mu    sync.Mutex
	buf   bytes.Buffer
	done  bool
	scope string
}

var consentURL = regexp.MustCompile(`https://\S+response_type=code\S*|https://\S+\?\S*client_id=\S+`)

func (b *browser) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Write(p)
	raw := consentURL.FindString(b.buf.String())
	if i := strings.Index(b.buf.String(), b.cloud+"/consent?"); i >= 0 && !b.done {
		if line, _, ok := strings.Cut(b.buf.String()[i:], "\n"); ok {
			b.done = true
			go func() {
				if resp, err := http.Get(line); err == nil {
					resp.Body.Close()
				}
			}()
		}
		return len(p), nil
	}
	if raw == "" || b.done {
		return len(p), nil
	}
	b.done = true
	u, err := url.Parse(raw)
	if err != nil {
		return 0, err
	}
	q := u.Query()
	b.scope = q.Get("scope")
	go func() {
		resp, err := http.Get(q.Get("redirect_uri") + "?code=CODE&state=" + q.Get("state"))
		if err == nil {
			resp.Body.Close()
		}
	}()
	return len(p), nil
}

// Log in to Gmail and Chat, export, and run their commands from CONFIG_DATA in
// an empty home — through the hive cloud and with the user's own client.
func TestGmailAndChatFromExportedToken(t *testing.T) {
	for _, client := range []string{"cloud", "own"} {
		t.Run(client, func(t *testing.T) {
			t.Setenv("GOOGLE_CLI_HOME", t.TempDir())
			for _, k := range []string{"GOOGLE_CLI_CLIENT_SECRET_FILE", "GOOGLE_CLI_AGENT_MODE", "GOOGLE_CLI_OUTPUT", "GOOGLE_CLI_TIMEOUT"} {
				t.Setenv(k, "")
			}
			var mu sync.Mutex
			var forms []url.Values
			var paths []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				if strings.HasSuffix(r.URL.Path, "/token") {
					_ = r.ParseForm()
					forms = append(forms, r.PostForm)
					_, _ = io.WriteString(w, `{"access_token":"A","refresh_token":"REFRESH","expires_in":3600}`)
					return
				}
				paths = append(paths, r.URL.Path)
				_, _ = io.WriteString(w, `{}`)
			}))
			t.Cleanup(srv.Close)
			to, _ := url.Parse(srv.URL)
			origT := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = origT })
			http.DefaultTransport = redirect{to, origT}

			c := cloudtest.New(t)
			c.Enabled = []string{"gmail", "chat"}
			c.Scopes = func(map[string]string) []string { return nil }
			for _, k := range []string{"GOOGLE_CLI_CLIENT_ID", "GOOGLE_CLI_CLIENT_SECRET", "GOOGLE_CLI_REFRESH_TOKEN", "GOOGLE_CLI_PROFILE", "GOOGLE_CLI_BUILTIN_CLIENT", config.ConfigDataEnv} {
				t.Setenv(k, "")
			}
			section := "    builtin_client: true\n"
			wantID := ""
			if client == "own" {
				section = "    client_id: own-id\n    client_secret: own-secret\n"
				wantID = "own-id"
			}
			t.Setenv(config.ConfigDataEnv, "profiles:\n  me:\n"+section)

			b := &browser{cloud: c.URL}
			var out bytes.Buffer
			cmd := NewRootCmd()
			cmd.SetOut(&out)
			cmd.SetErr(b)
			cmd.SetArgs([]string{"--agent", "auth", "login", "--profile", "me", "--services", "gmail,chat", "--no-browser", "--print-refresh-token", "--timeout", "10s"})
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			if client == "own" {
				if !strings.Contains(b.scope, "gmail.modify") || !strings.Contains(b.scope, "chat.messages") || strings.Contains(b.scope, "calendar") {
					t.Errorf("scope = %q", b.scope)
				}
			} else if got := fmt.Sprint(c.Requests("start")[0]["services"]); got != "map[chat:write gmail:write]" {
				t.Errorf("services = %s", got)
			}
			token, _ := data(t, out.String())["refreshToken"].(string)

			home := t.TempDir()
			t.Setenv("GOOGLE_CLI_HOME", home)
			t.Setenv(config.ConfigDataEnv, "profiles:\n  me:\n"+section+"    refresh_token: "+token+"\n")
			for _, args := range [][]string{{"gmail", "message", "list"}, {"chat", "space", "list"}} {
				if _, err := run(t, append(args, "--profile", "me")...); err != nil {
					t.Fatalf("%v: %v", args, err)
				}
				if client == "cloud" {
					got := c.Requests("refresh")
					if len(forms) != 0 || len(got) == 0 || got[len(got)-1]["refresh_token"] != token {
						t.Errorf("%v: %v %v", args, forms, got)
					}
				} else if form := forms[len(forms)-1]; form.Get("client_id") != wantID || form.Get("refresh_token") != "REFRESH" {
					t.Errorf("%v: %v", args, form)
				}
			}
			if got := strings.Join(paths, " "); !strings.Contains(got, "/gmail/v1/") || !strings.Contains(got, "/v1/spaces") {
				t.Errorf("paths = %s", got)
			}
			if entries, _ := os.ReadDir(home); len(entries) != 0 {
				t.Errorf("files in home: %v", entries)
			}
		})
	}
}
