// @author Seok Kyun. Choi.
// @since 2026-07-03
package cliutil

import (
	"io"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// Meta carries pagination info for agent-mode list responses.
type Meta = agent.Meta

// WriteResult renders a successful command result. In agent mode it wraps
// data (and meta, when given) in the {"status":"success",...} envelope and
// always emits JSON, ignoring cfg.Output.Format. Otherwise it defers to
// output.Write using the configured format.
func WriteResult(w io.Writer, cfg *config.Config, data any, meta *Meta) error {
	if !cfg.Agent.Enabled {
		return output.Write(w, output.Format(cfg.Output.Format), data)
	}

	return agent.WriteSuccess(w, data, meta)
}
