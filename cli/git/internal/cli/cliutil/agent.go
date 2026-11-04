// @author Seok Kyun. Choi.
// @since 2026-07-13
package cliutil

import (
	"io"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
)

// Meta carries auxiliary info for agent-mode responses (e.g. result count).
type Meta = agent.Meta

// WriteAgentSuccess writes the {"status":"success","data":...,"meta":...}
// envelope documented in docs/design.md to w. data is typically a slice of
// per-repository or per-project results (see runner.RepoResult,
// runner.CloneResult) — the envelope's own status only reflects whether the
// command itself ran, not whether every item inside data succeeded.
func WriteAgentSuccess(w io.Writer, data any, meta *Meta) error {
	return agent.WriteSuccess(w, data, meta)
}
