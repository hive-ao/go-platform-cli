// @author Seok Kyun. Choi.
// @since 2026-07-02
package cliutil

import (
	"github.com/spf13/pflag"

	"go-gitlab-cli/internal/config"
)

// ResolveAgentMode determines whether AI 에이전트 모드 is active, using the
// same priority as config.Load (Flag > GITLAB_CLI_AGENT_MODE > config.yaml).
// It only looks at the global persistent flags (--agent, --config, --host,
// --token), so it can run once before Cobra dispatches to a subcommand —
// every subcommand shares the same agent/config resolution.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("gitlab-cli-agent-detect", pflag.ContinueOnError)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	fs.String("config", "", "")
	fs.String("host", "", "")
	fs.String("token", "", "")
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
