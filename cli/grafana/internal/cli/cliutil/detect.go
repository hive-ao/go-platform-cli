// @author Seok Kyun. Choi.
// @since 2026-07-19
package cliutil

import (
	"io"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

// ResolveAgentMode determines whether AI 에이전트 모드 is active, using the
// same priority as config.Load (Flag > GRAFANA_CLI_AGENT_MODE > config.yaml).
// It only looks at the global persistent flags (--agent, --config, --profile,
// --host, --token), so it can run once before Cobra dispatches to a subcommand —
// every subcommand shares the same agent/config resolution.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("grafana-cli-agent-detect", pflag.ContinueOnError)
	// This flag set never produces user-facing output: -h/--help would
	// otherwise make pflag print its own usage text before Cobra gets a
	// chance to run (pflag special-cases -h/--help regardless of the
	// UnknownFlags allowlist below).
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	fs.String("config", "", "")
	fs.String("profile", "", "")
	fs.String("host", "", "")
	fs.String("token", "", "")
	fs.Bool("agent", false, "")

	if err := fs.Parse(args); err != nil {
		return false
	}

	cfg, err := config.LoadGlobal(fs)
	if err != nil {
		agent, _ := fs.GetBool("agent")
		return agent
	}
	return cfg.Agent.Enabled
}
