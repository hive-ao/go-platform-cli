// @author Seok Kyun. Choi.
// @since 2026-12-25

package cli

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin/cloudtest"
)

// useEndpoint points every credential's API calls at the fake API.
func (e *env) useEndpoint() {
	orig := cliutil.Endpoint
	e.t.Cleanup(func() { cliutil.Endpoint = orig })
	cliutil.Endpoint = e.api.String()
}

// serviceAccountKey writes a throwaway key of a made-up service account. Its
// token endpoint is a local fake that issues the token "key:<name>".
func serviceAccountKey(t *testing.T, name string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"key:`+name+`","token_type":"Bearer","expires_in":3600}`)
	}))
	t.Cleanup(srv.Close)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(map[string]string{
		"type":           "service_account",
		"client_email":   name + "@test.invalid",
		"private_key_id": name,
		"private_key":    string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		"token_uri":      srv.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), name+".json")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// who names the credential behind a bearer token: a service account's token is
// "key:<name>", a login token names its account.
func who(bearer string) string {
	if strings.HasPrefix(bearer, "key:") {
		return bearer
	}
	return "login:" + cloudtest.Account(bearer)
}

// files reads every file in the CLI's home directory.
func (e *env) files() map[string]string {
	e.t.Helper()
	dir := filepath.Join(e.home, ".ga4-cli")
	entries, err := os.ReadDir(dir)
	if err != nil {
		e.t.Fatal(err)
	}
	m := map[string]string{}
	for _, f := range entries {
		if strings.HasSuffix(f.Name(), ".lock") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			e.t.Fatal(err)
		}
		m[f.Name()] = string(b)
	}
	return m
}

func (e *env) writeConfig(content string) {
	e.t.Helper()
	dir := filepath.Join(e.home, ".ga4-cli")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(content), 0o600); err != nil {
		e.t.Fatal(err)
	}
}

// One config holds a service account on default.* and on a profile, a login
// profile and a profile with neither, while ADC is set up on the machine.
func TestMixedCredentialsStayApart(t *testing.T) {
	e := newEnv(t)
	e.useEndpoint()
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", serviceAccountKey(t, "adc"))
	e.writeConfig("default:\n  credentials_file: " + serviceAccountKey(t, "shared") + "\n" +
		"profiles:\n" +
		"  robot:\n    credentials_file: " + serviceAccountKey(t, "robot") + "\n" +
		"  me:\n    default_property: \"1\"\n" +
		"  machine:\n    default_property: \"2\"\n")
	// A login left on a key's profile does not replace the key.
	e.cloud.Account = "eve"
	e.json("auth", "login", "--profile", "robot")
	e.cloud.Account = "alice"
	e.json("auth", "login", "--profile", "me")

	for _, tc := range []struct{ profile, want string }{
		{"default", "key:shared"},
		{"robot", "key:robot"},
		{"me", "login:alice"},
		{"machine", "key:adc"},
	} {
		n := len(e.bearers)
		if _, _, err := e.run("account", "summaries", "--profile", tc.profile); err != nil {
			t.Fatalf("%s: %v", tc.profile, err)
		}
		if len(e.bearers) != n+1 {
			t.Fatalf("%s: %d requests", tc.profile, len(e.bearers)-n)
		}
		if got := who(e.bearers[n]); got != tc.want {
			t.Errorf("%s called as %s, want %s", tc.profile, got, tc.want)
		}
	}
}

func TestLoginAndLogoutKeepOtherFiles(t *testing.T) {
	e := newEnv(t)
	e.writeConfig("profiles:\n  robot:\n    credentials_file: /nowhere/key.json\n  me:\n    default_property: \"1\"\n")
	for _, account := range []string{"alice", "bob"} {
		e.cloud.Account = account
		e.json("auth", "login", "--profile", account)
	}
	before := e.files()

	e.cloud.Account = "carol"
	e.json("auth", "login", "--profile", "me")
	after := e.files()
	if after["token-me.json"] == "" {
		t.Fatalf("no token file: %v", after)
	}
	delete(after, "token-me.json")
	if !maps.Equal(before, after) {
		t.Errorf("login changed other files: %v -> %v", before, after)
	}

	e.json("auth", "logout", "--profile", "me")
	if after := e.files(); !maps.Equal(before, after) {
		t.Errorf("logout changed other files: %v -> %v", before, after)
	}
}

func TestLoginTokenCallsEveryAPI(t *testing.T) {
	e := newEnv(t)
	e.useEndpoint()
	e.cloud.Account = "bob"
	e.json("auth", "login", "--profile", "other")
	e.cloud.Account = "alice"
	e.json("auth", "login")

	for _, tc := range []struct {
		args []string
		path string
	}{
		{[]string{"report", "run", "--property", "1", "--metrics", "sessions"}, "/v1beta/properties/1:runReport"},
		{[]string{"report", "realtime", "--property", "1", "--metrics", "activeUsers"}, "/v1beta/properties/1:runRealtimeReport"},
		{[]string{"account", "summaries"}, "/v1beta/accountSummaries"},
		{[]string{"api", "/v1beta/properties/1/metadata"}, "/v1beta/properties/1/metadata"},
		{[]string{"api", "/v1beta/accounts", "--api", "admin"}, "/v1beta/accounts"},
	} {
		n := len(e.bearers)
		if _, _, err := e.run(tc.args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		if len(e.bearers) != n+1 {
			t.Fatalf("%v: %d requests", tc.args, len(e.bearers)-n)
		}
		if got := who(e.bearers[n]); got != "login:alice" || e.paths[n] != tc.path {
			t.Errorf("%v: %s called %s", tc.args, got, e.paths[n])
		}
	}
}
