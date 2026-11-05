// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"io"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// Meta carries pagination info for agent-mode list responses. Only
// `thread view` sets it (total replies, truncated when only the newest
// --limit were returned); every other WriteResult call passes nil.
type Meta = agent.Meta

// WriteResult renders a successful command result. In agent mode it wraps
// data (and meta, when given) in the {"status":"success",...} envelope
// documented in docs/design.md and always emits JSON, ignoring
// cfg.Output.Format. Otherwise it defers to output.Write using the
// configured format.
func WriteResult(w io.Writer, cfg *config.Config, data any, meta *Meta) error {
	if !cfg.Agent.Enabled {
		return output.Write(w, output.Format(cfg.Output.Format), data)
	}

	return agent.WriteSuccess(w, data, meta)
}
