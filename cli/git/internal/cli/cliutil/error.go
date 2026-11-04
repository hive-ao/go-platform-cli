// @author Seok Kyun. Choi.
// @since 2026-07-13
package cliutil

import (
	"encoding/json"
	"io"
)

type errorEnvelope struct {
	Status string      `json:"status"`
	Error  errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PrintAgentError writes the {"status":"error","error":{...}} envelope
// documented in docs/design.md to w. It is only meant for errors that
// prevented the command itself from running (invalid --baseDir, git not on
// PATH, unreadable config) — per-repository failures within a successful
// command run are reported inside WriteAgentSuccess's data instead (see
// runner.RepoResult, runner.CloneResult).
func PrintAgentError(w io.Writer, err error) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(errorEnvelope{Status: "error", Error: errorDetail{Code: "command_failed", Message: err.Error()}})
}
