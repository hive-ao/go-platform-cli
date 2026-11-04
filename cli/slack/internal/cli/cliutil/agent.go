// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"encoding/json"
	"io"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/output"
)

// Meta carries pagination info for agent-mode list responses. None of the
// current commands paginate their MCP-facing output (the underlying SDK
// already fully paginates internally and returns full lists), so every
// WriteResult call today passes nil — kept for parity with sibling CLIs.
type Meta struct {
	Total   int `json:"total,omitempty"`
	Page    int `json:"page,omitempty"`
	PerPage int `json:"per_page,omitempty"`
}

type successEnvelope struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
	Meta   *Meta  `json:"meta,omitempty"`
}

// WriteResult renders a successful command result. In agent mode it wraps
// data (and meta, when given) in the {"status":"success",...} envelope
// documented in docs/design.md and always emits JSON, ignoring
// cfg.Output.Format. Otherwise it defers to output.Write using the
// configured format.
func WriteResult(w io.Writer, cfg *config.Config, data any, meta *Meta) error {
	if !cfg.Agent.Enabled {
		return output.Write(w, output.Format(cfg.Output.Format), data)
	}

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(successEnvelope{Status: "success", Data: data, Meta: meta})
}
