// @author Seok Kyun. Choi.
// @since 2026-11-05
package cliutil

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
)

const debugTestToken = "glpat-debug-secret"

func TestEnableHTTPDebug_PrintsRequestAndResponse(t *testing.T) {
	body := `{"total":{"count":3},"test_suites":[]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	var buf bytes.Buffer
	t.Cleanup(EnableHTTPDebug(&buf))

	client, err := api.NewClient(server.URL, debugTestToken, 5)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	got, err := api.GetPipelineTestReportSummary(context.Background(), client, "grp/proj", 7)
	if err != nil {
		t.Fatalf("GetPipelineTestReportSummary: %v", err)
	}
	if got.Total.Count != 3 {
		t.Errorf("response body was consumed: total.count = %d, want 3", got.Total.Count)
	}

	out := buf.String()
	for _, want := range []string{"GET ", "/api/v4/projects/grp%2Fproj/pipelines/7/test_report_summary", "200 OK", body} {
		if !strings.Contains(out, want) {
			t.Errorf("debug output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, debugTestToken) {
		t.Errorf("debug output leaks the token:\n%s", out)
	}
}

func TestEnableHTTPDebug_RedactsTokenInQueryAndBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"echo":"`+debugTestToken+`"}`)
	}))
	defer server.Close()

	var buf bytes.Buffer
	t.Cleanup(EnableHTTPDebug(&buf))

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/x?private_token="+debugTestToken+"&page=2", nil)
	req.Header.Set("Authorization", "Bearer "+debugTestToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	_ = resp.Body.Close()

	out := buf.String()
	if strings.Contains(out, debugTestToken) {
		t.Errorf("debug output leaks the token:\n%s", out)
	}
	for _, want := range []string{"private_token=%5BREDACTED%5D", "page=2", `{"echo":"[REDACTED]"}`} {
		if !strings.Contains(out, want) {
			t.Errorf("debug output missing %q:\n%s", want, out)
		}
	}
}

func TestEnableHTTPDebug_RestoreDisablesOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()

	var buf bytes.Buffer
	EnableHTTPDebug(&buf)()

	resp, err := http.Get(server.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	_ = resp.Body.Close()
	if buf.Len() != 0 {
		t.Errorf("output after restore: %q", buf.String())
	}
}
