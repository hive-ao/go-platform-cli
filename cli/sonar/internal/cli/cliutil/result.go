// @author Seok Kyun. Choi.
// @since 2026-10-10
package cliutil

import (
	"encoding/json"
	"io"

	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/output"
)

// Meta carries list info for agent-mode responses.
type Meta struct {
	Total int `json:"total,omitempty"`
	// Truncated is true when the server holds more matches than were returned.
	Truncated bool `json:"truncated,omitempty"`
}

type successEnvelope struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
	Meta   *Meta  `json:"meta,omitempty"`
}

// WriteResult renders a successful command result. In agent mode it wraps
// data (and meta, when given) in the {"status":"success",...} envelope and
// always emits JSON, ignoring cfg.Output.Format. Otherwise it defers to
// output.Write using the configured format.
func WriteResult(w io.Writer, cfg *config.Config, data any, meta *Meta) error {
	if !cfg.Agent.Enabled {
		return output.Write(w, output.Format(cfg.Output.Format), data)
	}

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(successEnvelope{Status: "success", Data: data, Meta: meta})
}
