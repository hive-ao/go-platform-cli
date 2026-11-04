// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"io"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/config"
)

// ResolveAgentMode determines whether AI 에이전트 모드 is active, using the
// same priority as config.Load (Flag > KAFKA_CLI_AGENT_MODE > config.yaml).
// It only looks at the global persistent flags (--agent, --config,
// --profile, --bootstrap-servers, --client-id), so it can run once before Cobra
// dispatches to a subcommand — every subcommand shares the same
// agent/config resolution.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("kafka-cli-agent-detect", pflag.ContinueOnError)
	// This flag set never produces user-facing output: -h/--help would
	// otherwise make pflag print its own usage text before Cobra gets a
	// chance to run (pflag special-cases -h/--help regardless of the
	// UnknownFlags allowlist below).
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	fs.String("config", "", "")
	fs.String("profile", "", "")
	fs.StringSlice("bootstrap-servers", nil, "")
	fs.String("client-id", "", "")
	fs.Bool("agent", false, "")

	if err := fs.Parse(args); err != nil {
		return false
	}

	// LoadSettings, not Load: an unknown --profile must still be reported
	// in the agent-mode envelope when agent.enabled comes from the file/env.
	cfg, err := config.LoadSettings(fs)
	if err != nil {
		agent, _ := fs.GetBool("agent")
		return agent
	}
	return cfg.Agent.Enabled
}
