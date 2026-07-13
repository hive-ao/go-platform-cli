// @author Seok Kyun. Choi.
// @since 2026-07-13
package cliutil

import (
	"encoding/json"
	"io"
)

// Meta carries auxiliary info for agent-mode responses (e.g. result count).
type Meta struct {
	Total int `json:"total,omitempty"`
}

type successEnvelope struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
	Meta   *Meta  `json:"meta,omitempty"`
}

// WriteAgentSuccess writes the {"status":"success","data":...,"meta":...}
// envelope documented in docs/design.md to w. data is typically a slice of
// per-repository or per-project results (see runner.RepoResult,
// runner.CloneResult) — the envelope's own status only reflects whether the
// command itself ran, not whether every item inside data succeeded.
func WriteAgentSuccess(w io.Writer, data any, meta *Meta) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(successEnvelope{Status: "success", Data: data, Meta: meta})
}
