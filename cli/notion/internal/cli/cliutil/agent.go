// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"io"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/config"
)

// ResolveAgentMode는 --agent > NOTION_CLI_AGENT_MODE > 설정 파일 순으로 에이전트 모드를 정한다.
// Cobra가 하위 명령으로 가기 전에 한 번 부르므로 전역 플래그만 본다.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("notion-cli-agent-detect", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	for _, n := range []string{"config", "profile", "url"} {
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
