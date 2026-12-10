// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"io"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/config"
)

// ResolveAgentMode는 cobra가 하위 명령으로 넘기기 전에 에이전트 모드인지 알아낸다(플래그 >
// TELEGRAM_CLI_AGENT_MODE > 설정). 전역 플래그(--agent·--config·--profile·--bot-token)만 본다.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("telegram-cli-agent-detect", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	fs.String("config", "", "")
	fs.String("profile", "", "")
	fs.String("bot-token", "", "")
	fs.Bool("agent", false, "")

	if err := fs.Parse(args); err != nil {
		return false
	}
	cfg, err := config.Load(fs)
	if err != nil {
		a, _ := fs.GetBool("agent")
		return a
	}
	return cfg.Agent.Enabled
}
