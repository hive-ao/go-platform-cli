// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/auth"
	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/bot"
	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
	configcmd "github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/user"
)

// Execute는 루트 명령을 실행하고 종료 코드를 돌려준다. 오류는 에이전트 모드면 JSON 봉투로, 아니면
// 텍스트로 stderr에 쓴다.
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
		Use:           "telegram-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "텔레그램 봇 API·사용자 계정 API로 메시지·채팅·파일·연락처를 다루는 CLI",
		Long: `telegram-cli는 텔레그램을 두 갈래로 덮는다.

  bot   봇 API(봇 토큰) — 메시지 받기(getUpdates)·보내기·편집·전달, 파일 올리기·내려받기,
        채팅 정보, 웹훅. 타입 명령에 없는 메서드는 'api'로 부른다.
  user  사용자 계정 API(MTProto, api id·api hash·로그인 세션) — 대화 목록·메시지 읽기·보내기·검색, 연락처.
        MTProto는 gotd/td(순수 Go)를 쓴다. 로그인은 사람이 터미널에서 'auth login'을 한 번 한다.

주의: 계정 API를 자동화에 쓰면 텔레그램이 계정을 제한하거나 정지할 수 있다. 보내기 사이 최소 간격과
FLOOD_WAIT 대기(30초 상한)를 넣었지만 대량 전송은 하지 않는다. 메시지 삭제·세션 폐기(auth logout)는
되돌릴 수 없어 ~/.config/hive-cli/allow.yaml에 사람이 허용하기 전에는 막혀 있다.

설정은 --config 또는 ~/.telegram-cli/config.yaml이다. 값 우선순위는 플래그 > 환경변수(TELEGRAM_CLI_*) > 설정이다.
설정 파일 내용 전체를 TELEGRAM_CLI_CONFIG_DATA(같은 YAML)로 줄 수도 있다 — 그러면 파일을 읽지도 쓰지도 않는다.
계정(워크스페이스)이 여럿이면 profiles.<이름>에 두고 --profile로 고른다.

--agent를 주면 항상 JSON으로 출력하고 프롬프트를 하지 않는다 — n8n·Claude Code 같은 자동화용.`,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}

	pf := cmd.PersistentFlags()
	pf.String("config", "", "설정 파일 경로 (기본값: ~/.telegram-cli/config.yaml)")
	pf.String("profile", "", "연결 프로필 이름 (기본값: TELEGRAM_CLI_PROFILE → default.profile → default)")
	pf.String("bot-token", "", "봇 토큰 (설정 덮어쓰기)")
	pf.Bool("json", false, "JSON 형식으로 출력")
	pf.Bool("yaml", false, "YAML 형식으로 출력")
	pf.Bool("no-color", false, "컬러 출력 비활성화")
	pf.Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력, 프롬프트 없음)")

	cmd.AddCommand(
		apicmd.NewCommand(), configcmd.NewCommand(), auth.NewCommand(), bot.NewCommand(), user.NewCommand(),
	)
	return cmd
}
