// @author Seok Kyun. Choi.
// @since 2026-07-13
package cliutil

import (
	"io"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
)

// PrintAgentError writes the {"status":"error","error":{...}} envelope
// documented in docs/design.md to w. It is only meant for errors that
// prevented the command itself from running (invalid --baseDir, git not on
// PATH, unreadable config) — per-repository failures within a successful
// command run are reported inside WriteAgentSuccess's data instead (see
// runner.RepoResult, runner.CloneResult).
func PrintAgentError(w io.Writer, err error) {
	_ = agent.WriteError(w, "command_failed", err.Error())
}
