// @author Seok Kyun. Choi.
// @since 2026-08-23
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/channel"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
	configcmd "github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/dm"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/message"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/thread"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/user"
)

// Execute runs the root command and returns the process exit code. On
// error it prints the JSON error envelope (AI 에이전트 모드) or plain text,
// matching whichever agent-mode resolution the failed command itself would
// have used — see cliutil.ResolveAgentMode.
func Execute() int {
	agentMode := cliutil.ResolveAgentMode(os.Args[1:])

	err := newRootCmd().Execute()
	if err == nil {
		return 0
	}

	if agentMode {
		cliutil.PrintAgentError(os.Stderr, err)
	} else {
		fmt.Fprintln(os.Stderr, err)
	}

	return cliutil.ExitCode(err)
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "slack-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "Slack 채널·메시지·사용자를 조회·전송하는 CLI",
		Long: `slack-cli는 go-integrations-sdk/pkg/slack 위에 얹은 CLI로,
Slack 채널·스레드·사용자를 조회하고 메시지를 전송한다.

Socket Mode(이벤트 수신)와 메시지 삭제는 제공하지 않는다 —
내부적으로 쓰는 SDK 자체가 그 기능을 갖고 있지 않기 때문이다.

설정은 --config 플래그로 지정하거나 기본값 ~/.slack-cli/config.yaml을 사용하며,
CLI 플래그 > 환경변수(SLACK_CLI_*) > config.yaml 순으로 병합된다.
워크스페이스가 여럿이면 profiles.<이름>.bot_token에 두고 --profile로 고른다.

--agent 플래그를 주면 항상 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.slack-cli/config.yaml)")
	cmd.PersistentFlags().String("profile", "", "연결 프로필 이름 (기본값: SLACK_CLI_PROFILE → default.profile → default)")
	cmd.PersistentFlags().String("bot-token", "", "Slack 봇 토큰 (config 오버라이드)")
	cmd.PersistentFlags().Bool("json", false, "JSON 형식으로 출력")
	cmd.PersistentFlags().Bool("yaml", false, "YAML 형식으로 출력")
	cmd.PersistentFlags().Bool("no-color", false, "컬러 출력 비활성화")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력)")

	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(configcmd.NewCommand())
	cmd.AddCommand(channel.NewCommand())
	cmd.AddCommand(message.NewCommand())
	cmd.AddCommand(thread.NewCommand())
	cmd.AddCommand(user.NewCommand())
	cmd.AddCommand(dm.NewCommand())

	return cmd
}
