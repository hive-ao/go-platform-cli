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
	v, _ := cmd.Flags().GetBool("agent")
	return v
}

// JSONMode reports whether --json was given (plain JSON without the agent
// envelope).
func JSONMode(cmd *cobra.Command) bool {
	v, _ := cmd.Flags().GetBool("json")
	return v
}

// ResolveAgentMode looks for --agent in raw command-line args. Run uses it to
// format errors that Cobra raises before any command runs (unknown flag,
// missing argument), when AgentMode cannot be asked yet.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("client-cli-agent-detect", pflag.ContinueOnError)
	// -h/--help would otherwise make pflag print its own usage text.
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	agentMode := fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		return false
	}
	return *agentMode
}

// WriteResult renders a successful result: the {"status":"success",...}
// envelope in agent mode, plain indented JSON with --json, otherwise human
// (a table when data implements output.Tabler).
func WriteResult(cmd *cobra.Command, data any, human any) error {
	w := cmd.OutOrStdout()
	if AgentMode(cmd) {
		return agent.WriteSuccess(w, data, nil, agent.Compact())
	}
	if JSONMode(cmd) {
		return output.Write(w, output.FormatJSON, data)
	}
	return output.WriteHuman(w, human)
}
