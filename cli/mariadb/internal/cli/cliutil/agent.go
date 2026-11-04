// @author Seok Kyun. Choi.
// @since 2026-10-22
package cliutil

import (
	"io"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// AgentMode reports whether --agent was given to cmd or any of its parents.
func AgentMode(cmd *cobra.Command) bool {
	agent, _ := cmd.Flags().GetBool("agent")
	return agent
}

// ResolveAgentMode looks for --agent in raw command-line args. Execute uses
// it to format errors that Cobra raises before any command runs (unknown
// flag, missing --sql), when AgentMode cannot be asked yet.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("mariadb-cli-agent-detect", pflag.ContinueOnError)
	// -h/--help would otherwise make pflag print its own usage text.
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	agentMode := fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		return false
	}
	return *agentMode
}

// WriteResult renders a successful result. In agent mode it writes the
// {"status":"success","data":...} envelope as JSON; otherwise it writes data
// for a person via output.Write.
func WriteResult(w io.Writer, agentMode bool, data any) error {
	if !agentMode {
		return output.WriteHuman(w, data)
	}
	return agent.WriteSuccess(w, data, nil, agent.Compact())
}
