// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"io"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/config"
)

// ResolveAgentMode tells whether JSON-only output is on, before Cobra has
// dispatched, with the same priority as config.Load.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("m365-cli-agent-detect", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	fs.String("config", "", "")
	fs.String("client-id", "", "")
	fs.String("tenant", "", "")
	fs.String("profile", "", "")
	fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		return false
	}
	cfg, err := config.Load(fs)
	if err != nil {
		agent, _ := fs.GetBool("agent")
		return agent
	}
	return cfg.Agent.Enabled
}
