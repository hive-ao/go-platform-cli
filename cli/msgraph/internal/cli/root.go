// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/auth"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/calendar"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	configcmd "github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/drive"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/mail"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/onenote"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/todo"
)

// Execute runs the root command and returns the process exit code.
func Execute() int {
	agentMode := cliutil.ResolveAgentMode(os.Args[1:])
	err := NewRootCmd().Execute()
	if err == nil {
		return 0
	}
	if agentMode {
		cliutil.PrintAgentError(os.Stderr, err)
	} else {
		fmt.Fprintln(os.Stderr, cliutil.HumanMessage(err))
	}
	return cliutil.ExitCode(err)
}

// NewRootCmd builds the full command tree.
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "m365-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "Microsoft 365(메일·캘린더·To Do·OneDrive·OneNote)를 Microsoft Graph로 다루는 CLI",
		Long: `m365-cli는 Microsoft Graph v1.0 위에서 메일, 캘린더, To Do, OneDrive, OneNote를 터미널에서
다룬다. 개인(Outlook.com) 계정과 회사·학교 계정 모두 쓴다.

인증은 OAuth 2.0 공용 클라이언트(루프백 리디렉트 + PKCE)다. Azure에 앱을 등록해 클라이언트 ID를
설정한 뒤 'm365-cli auth login'으로 한 번 로그인하면 리프레시 토큰이 저장되고 이후 자동 갱신된다.
회사 계정은 조직 관리자 동의가 필요할 수 있다 — 그때는 동의 요청 주소를 안내한다.

삭제 명령은 없다. 되돌릴 수 없는 명령(메일 보내기·초대 응답·초대 보내기·공유 링크·덮어쓰기)은
~/.config/hive-cli/allow.yaml에 사람이 적어 둔 것만 실행한다.

설정은 --config 또는 ~/.m365-cli/config.yaml이고, M365_CLI_CONFIG_DATA에 같은 YAML을 주면 파일 대신
쓴다. CLI 플래그 > 환경변수(M365_CLI_*) > 설정 순으로 병합된다.

--agent를 주면 항상 JSON으로 출력하고 프롬프트를 쓰지 않는다.`,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	pf := cmd.PersistentFlags()
	pf.String("config", "", "설정 파일 경로 (기본값: ~/.m365-cli/config.yaml)")
	pf.String("client-id", "", "Azure 앱(클라이언트) ID (설정 덮어쓰기)")
	pf.String("tenant", "", "테넌트: common(기본)·organizations·consumers·테넌트 ID·도메인")
	pf.String("profile", "", "프로필 이름 — 계정마다 토큰 파일을 따로 쓴다 (기본값: default)")
	pf.Bool("json", false, "JSON 형식으로 출력")
	pf.Bool("yaml", false, "YAML 형식으로 출력")
	pf.Bool("no-color", false, "컬러 출력 비활성화")
	pf.Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력, 프롬프트 없음)")

	cmd.AddCommand(apicmd.NewCommand(), configcmd.NewCommand(), auth.NewCommand(),
		mail.NewCommand(), calendar.NewCommand(), todo.NewCommand(), drive.NewCommand(), onenote.NewCommand())
	return cmd
}
