// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"io"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// AgentMode reports whether --agent was given to cmd or any of its parents.
func AgentMode(cmd *cobra.Command) bool {
	agent, _ := cmd.Flags().GetBool("agent")
	return agent
}

// ResolveAgentMode looks for --agent in raw command-line args. Execute uses
// it to format errors that Cobra raises before any command runs (unknown
// flag, missing --db), when AgentMode cannot be asked yet.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("sqlite-cli-agent-detect", pflag.ContinueOnError)
	// -h/--help would otherwise make pflag print its own usage text.
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	agentMode := fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		return false
	}
	return *agentMode
}

// WriteResult renders a successful result: the one-line
// {"status":"success","data":...} envelope with --agent, indented JSON with
// --json, otherwise human (a table when human implements output.Tabler).
func WriteResult(cmd *cobra.Command, data, human any) error {
	w := cmd.OutOrStdout()
	if AgentMode(cmd) {
		return agent.WriteSuccess(w, data, nil, agent.Compact())
	}
	if j, _ := cmd.Flags().GetBool("json"); j {
		return output.Write(w, output.FormatJSON, data)
	}
	return output.WriteHuman(w, human)
}
