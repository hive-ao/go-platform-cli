// @author Seok Kyun. Choi.
// @since 2026-11-05
package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRootDebugFlag_PrintsHTTPToStderrWithoutToken(t *testing.T) {
	const token = "glpat-root-debug-secret"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":{"count":4},"test_suites":[]}`))
	}))
	defer server.Close()

	prev := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = prev })

	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfgPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"--debug", "--json", "--config", cfgPath, "--host", server.URL, "--token", token,
		"--project", "grp/proj", "pipeline", "test-report", "7"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	errOut := stderr.String()
	for _, want := range []string{"GET ", "/pipelines/7/test_report_summary", "200 OK", `"count":4`} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr missing %q:\n%s", want, errOut)
		}
	}
	if strings.Contains(errOut+stdout.String(), token) {
		t.Errorf("output leaks the token:\nstdout=%s\nstderr=%s", stdout.String(), errOut)
	}
	if strings.Contains(stdout.String(), "[debug]") {
		t.Errorf("debug output went to stdout:\n%s", stdout.String())
	}
}
