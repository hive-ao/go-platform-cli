// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

type envelope struct {
	Status string         `json:"status"`
	Data   map[string]any `json:"data"`
	Error  struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// closedAllow points the allow file at a path that does not exist, so every
// guarded command is closed regardless of the machine running the tests.
func closedAllow(t *testing.T) {
	t.Helper()
	t.Cleanup(guard.SetPathForTest(filepath.Join(t.TempDir(), "none.yaml")))
}

func openAllow(t *testing.T, ops ...string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "allow.yaml")
	body := "client-cli:\n"
	for _, op := range ops {
		body += "  - " + op + "\n"
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(guard.SetPathForTest(p))
}

// runCLI runs client-cli with args and returns stdout, stderr and the exit code.
func runCLI(t *testing.T, stdin string, args ...string) (string, string, int) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, strings.NewReader(stdin), &out, &errb)
	return out.String(), errb.String(), code
}

// agentRun runs with --agent and decodes the envelope.
func agentRun(t *testing.T, args ...string) (envelope, int, string) {
	t.Helper()
	out, _, code := runCLI(t, "", append(args, "--agent")...)
	var env envelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("not one JSON envelope: %v\n%s", err, out)
	}
	if strings.Count(strings.TrimSpace(out), "\n") != 0 {
		t.Errorf("agent output is not one line: %q", out)
	}
	return env, code, out
}

func wantError(t *testing.T, env envelope, exit int, code string, wantExit int) {
	t.Helper()
	if env.Status != "error" || env.Error.Code != code || exit != wantExit {
		t.Fatalf("got status=%s code=%s exit=%d (%s), want error %s exit %d", env.Status, env.Error.Code, exit, env.Error.Message, code, wantExit)
	}
}

func wantSuccess(t *testing.T, env envelope, exit int) {
	t.Helper()
	if env.Status != "success" || exit != 0 {
		t.Fatalf("got status=%s exit=%d error=%+v, want success", env.Status, exit, env.Error)
	}
}

// get walks a decoded JSON value by keys ("a", "b") and array indexes (0).
func get(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[k]
		case int:
			a, _ := v.([]any)
			if k >= len(a) {
				return nil
			}
			v = a[k]
		}
	}
	return v
}
