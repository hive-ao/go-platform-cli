// @author Seok Kyun. Choi.
// @since 2026-07-13
package cliutil

import (
	"io"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// PrintAgentError writes the {"status":"error","error":{...}} envelope
// documented in docs/design.md to w. It is only meant for errors that
// prevented the command itself from running (invalid --baseDir, git not on
// PATH, unreadable config) — per-repository failures within a successful
// command run are reported inside WriteAgentSuccess's data instead (see
// runner.RepoResult, runner.CloneResult).
// A command closed by the allow file (pkg/guard) reports code "not_allowed".
func PrintAgentError(w io.Writer, err error) {
	code := "command_failed"
	if guard.IsNotAllowed(err) {
		code = guard.Code
	}
	_ = agent.WriteError(w, code, err.Error())
}
