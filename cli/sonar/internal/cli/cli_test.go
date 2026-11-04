// @author Seok Kyun. Choi.
// @since 2026-10-10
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

	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/cliutil"
)

// run executes the CLI with args against a config pointing at url and
// returns stdout and the command error.
func run(t *testing.T, cfgYAML string, args ...string) (stdout string, err error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if werr := os.WriteFile(path, []byte(cfgYAML), 0o600); werr != nil {
		t.Fatal(werr)
	}
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetArgs(append([]string{"--config", path, "--agent"}, args...))
	err = cmd.Execute()
	return out.String(), err
}

func TestAuthFailureIsAuthCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fake-token" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errors":[{"msg":"Invalid token"}]}`))
	}))
	defer srv.Close()

	_, err := run(t, "default:\n  url: "+srv.URL+"\n  token: fake-token\n", "project", "list")
	if err == nil {
		t.Fatal("want error")
	}
	var buf bytes.Buffer
	cliutil.PrintAgentError(&buf, err)
	var env struct{ Error struct{ Code string } }
	if jerr := json.Unmarshal(buf.Bytes(), &env); jerr != nil || env.Error.Code != "auth" {
		t.Errorf("error envelope = %s (code %q), want auth", buf.String(), env.Error.Code)
	}
	if cliutil.ExitCode(err) != 2 {
		t.Errorf("exit = %d, want 2", cliutil.ExitCode(err))
	}
}

func TestCloudWithoutOrganizationFailsBeforeRequest(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	defer srv.Close()

	_, err := run(t, "default:\n  url: "+srv.URL+"\n  type: cloud\n  token: x\n", "project", "list")
	if err == nil || cliutil.ExitCode(err) != 3 {
		t.Fatalf("want invalid_argument (3), got err=%v exit=%d", err, cliutil.ExitCode(err))
	}
	if called {
		t.Error("request must not be sent")
	}
}

func TestMissingURL(t *testing.T) {
	_, err := run(t, "default: {}\n", "project", "list")
	if err == nil || cliutil.ExitCode(err) != 3 {
		t.Errorf("want invalid_argument, got %v", err)
	}
}

func TestProfileSelectsCloudAndSendsOrganization(t *testing.T) {
	var org string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		org = r.URL.Query().Get("organization")
		_, _ = w.Write([]byte(`{"paging":{"total":1},"components":[{"key":"p","name":"P"}]}`))
	}))
	defer srv.Close()

	cfg := "default:\n  url: " + srv.URL + "\nprofiles:\n  cloud:\n    url: " + srv.URL + "\n    type: cloud\n    organization: my-org\n"
	out, err := run(t, cfg, "--profile", "cloud", "project", "list")
	if err != nil {
		t.Fatal(err)
	}
	if org != "my-org" {
		t.Errorf("organization = %q, want my-org", org)
	}
	var env struct {
		Status string
		Data   struct{ Projects []struct{ Key string } }
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil || env.Status != "success" || len(env.Data.Projects) != 1 || env.Data.Projects[0].Key != "p" {
		t.Errorf("output = %s", out)
	}
}

func TestCommandsRegistered(t *testing.T) {
	want := map[string]bool{"project list": true, "qualitygate status": true, "issue list": true,
		"measure get": true, "coverage files": true, "coverage lines": true, "rule view": true, "config init": true}
	root := newRootCmd()
	for path := range want {
		c, _, err := root.Find(strings.Fields(path))
		if err != nil || c == root {
			t.Errorf("command %q not found: %v", path, err)
		}
	}
}
