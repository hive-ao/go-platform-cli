// @author Seok Kyun. Choi.
// @since 2026-10-10
package cliutil

import (
	"io"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/config"
)

// ResolveAgentMode determines whether AI 에이전트 모드 is active, using the
// same priority as config.Load (Flag > SONAR_CLI_AGENT_MODE > config.yaml).
// It only looks at the global persistent flags, so it can run once before
// Cobra dispatches to a subcommand.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("sonar-cli-agent-detect", pflag.ContinueOnError)
	// -h/--help would otherwise make pflag print its own usage text before
	// Cobra gets a chance to run.
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	for _, n := range []string{"config", "profile", "url", "type", "organization"} {
		fs.String(n, "", "")
	}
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
