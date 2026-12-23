// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/ads"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/auth"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/calendar"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/chat"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/configcmd"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/contacts"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/docs"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/drive"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/forms"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/gmail"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/keep"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/meet"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/searchconsole"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/sheets"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/slides"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/tasks"
)

// Execute는 루트 명령을 실행하고 종료 코드를 돌려준다. 오류는 에이전트 모드면 JSON 봉투로,
// 아니면 한 줄 글로 stderr에 쓴다.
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

// NewRootCmd는 명령 트리 전체를 만든다.
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "google-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "구글 서비스(지메일·챗·캘린더·드라이브·문서·스프레드시트·광고 조회 등)를 다루는 CLI",
		Long: `google-cli는 구글 REST API(Gmail·Chat·Calendar·Drive·Keep·Docs·Sheets·Slides·Tasks·People·Forms·Meet·
Search Console·Google Ads)를 터미널에서 다룬다. 광고는 조회만 한다.

인증은 OAuth 2.0 사용자 동의다(설치형 앱, 루프백 리디렉트 + PKCE). 구글 클라우드에 자기 프로젝트를 만들고
"OAuth 클라이언트 ID(데스크톱 앱)"를 만들어 client_id·client_secret을 설정에 넣은 뒤
'google-cli auth login'으로 한 번 로그인한다. 문서·할일 같은 서비스는 --services로 골라 동의받는다. 리프레시 토큰은 ~/.google-cli/token.json(권한 600)에
저장되거나, 설정의 refresh_token(GOOGLE_CLI_REFRESH_TOKEN)으로 직접 줄 수 있다. 프로필(--profile)로 계정을 여럿 둔다.

챗·킵 API는 워크스페이스(회사) 계정에서만 되는 것으로 알려져 있다 — 개인 계정에서는 그 명령이
계정 종류 안내와 함께 실패한다. 로그인 때 서비스별 동의 범위를 고를 수 있다(auth login --services gmail:readonly,drive).

되돌릴 수 없는 명령(삭제·메일·챗 보내기·휴지통 비우기·링크 공유)은 기본으로 막혀 있고,
~/.config/hive-cli/allow.yaml에 사람이 명령 경로를 적어야 열린다.

설정은 --config 또는 ~/.google-cli/config.yaml이고 플래그 > 환경변수(GOOGLE_CLI_*) > 설정 파일 순으로 합쳐진다.
GOOGLE_CLI_CONFIG_DATA에 같은 YAML을 담으면 설정 파일 대신 그 값을 쓴다(디스크에 비밀을 남기지 않는다).

--agent를 주면 항상 JSON 봉투로 출력하고 프롬프트를 쓰지 않는다.`,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}

	pf := cmd.PersistentFlags()
	pf.String("config", "", "설정 파일 경로 (기본값: ~/.google-cli/config.yaml)")
	pf.String("client-secret-file", "", "OAuth 클라이언트 JSON 경로 (config 오버라이드)")
	pf.String("profile", "", "프로필 이름 — 계정마다 토큰 파일을 따로 쓴다 (기본값: default)")
	pf.Bool("json", false, "JSON 형식으로 출력")
	pf.Bool("yaml", false, "YAML 형식으로 출력")
	pf.Bool("no-color", false, "컬러 출력 비활성화")
	pf.Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력, 프롬프트 없음)")

	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(auth.NewCommand())
	cmd.AddCommand(configcmd.NewCommand())
	cmd.AddCommand(gmail.NewCommand())
	cmd.AddCommand(chat.NewCommand())
	cmd.AddCommand(calendar.NewCommand())
	cmd.AddCommand(drive.NewCommand())
	cmd.AddCommand(keep.NewCommand())
	cmd.AddCommand(docs.NewCommand())
	cmd.AddCommand(sheets.NewCommand())
	cmd.AddCommand(slides.NewCommand())
	cmd.AddCommand(tasks.NewCommand())
	cmd.AddCommand(contacts.NewCommand())
	cmd.AddCommand(forms.NewCommand())
	cmd.AddCommand(meet.NewCommand())
	cmd.AddCommand(searchconsole.NewCommand())
	cmd.AddCommand(ads.NewCommand())
	return cmd
}
