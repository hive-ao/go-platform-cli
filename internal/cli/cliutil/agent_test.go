// @author Seok Kyun. Choi.
// @since 2026-07-13
package cliutil

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestWriteAgentSuccess(t *testing.T) {
	var buf bytes.Buffer
	data := []map[string]any{{"repo": "a", "success": true}}
	if err := WriteAgentSuccess(&buf, data, &Meta{Total: 1}); err != nil {
		t.Fatalf("WriteAgentSuccess() error = %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, buf.String())
	}
	if got["status"] != "success" {
		t.Errorf("status = %v, want %q", got["status"], "success")
	}
	if got["data"] == nil {
		t.Errorf("data is missing from output: %v", got)
	}
	meta, ok := got["meta"].(map[string]any)
	if !ok || meta["total"] != float64(1) {
		t.Errorf("meta = %v, want {total:1}", got["meta"])
	}
}

func TestWriteAgentSuccessWithoutMeta(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteAgentSuccess(&buf, []string{}, nil); err != nil {
		t.Fatalf("WriteAgentSuccess() error = %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, buf.String())
	}
	if _, exists := got["meta"]; exists {
		t.Errorf("meta present in output, want omitted when nil: %v", got)
	}
}
