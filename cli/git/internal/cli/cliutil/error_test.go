// @author Seok Kyun. Choi.
// @since 2026-07-13
package cliutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

func TestPrintAgentError(t *testing.T) {
	var buf bytes.Buffer
	PrintAgentError(&buf, errors.New("boom"))

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, buf.String())
	}
	if got["status"] != "error" {
		t.Errorf("status = %v, want %q", got["status"], "error")
	}
	errObj, ok := got["error"].(map[string]any)
	if !ok {
		t.Fatalf("error field missing or wrong type: %v", got["error"])
	}
	if errObj["message"] != "boom" {
		t.Errorf("error.message = %v, want %q", errObj["message"], "boom")
	}
	if errObj["code"] != "command_failed" {
		t.Errorf("error.code = %v, want %q", errObj["code"], "command_failed")
	}
}
