// @author Seok Kyun. Choi.
// @since 2026-10-22
package cliutil

import (
	"encoding/json"
	"io"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/mariadb/internal/output"
)

type successEnvelope struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
}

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
	agent := fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		return false
	}
	return *agent
}

// WriteResult renders a successful result. In agent mode it writes the
// {"status":"success","data":...} envelope as JSON; otherwise it writes data
// for a person via output.Write.
func WriteResult(w io.Writer, agent bool, data any) error {
	if !agent {
		return output.Write(w, data)
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(successEnvelope{Status: "success", Data: data})
}
