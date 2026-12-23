// @author Seok Kyun. Choi.
// @since 2026-10-09
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/account"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/auth"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	configcmd "github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/metadata"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/property"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/report"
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
		Use:           "ga4-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "Google Analytics(GA4) 계정·속성·보고서를 조회하는 CLI",
		Long: `ga4-cli는 go-integrations-sdk/pkg/ga4(조회 전용 클라이언트) 위에 얹은 CLI로,
GA4 계정·속성·차원/측정항목 메타데이터·보고서·실시간 보고서를 터미널에서 조회한다.

속성·전환 이벤트 생성/삭제 같은 쓰기 기능은 제공하지 않는다 — 내부적으로 쓰는 SDK가
조회 전용(analytics.readonly 스코프)이기 때문이다.

인증은 서비스 계정 키 파일(default.credentials_file), 구글 계정 로그인(auth login — 키가 필요 없다),
Application Default Credentials(GOOGLE_APPLICATION_CREDENTIALS 등) 순서로 고른다. 키·토큰은 로그에 남기지 않는다.

설정은 --config 플래그로 지정하거나 기본값 ~/.ga4-cli/config.yaml을 사용하며,
CLI 플래그 > 환경변수(GA4_CLI_*) > config.yaml 순으로 병합된다.
서비스 계정·속성이 여럿이면 profiles.<이름>으로 나누고 --profile(또는 GA4_CLI_PROFILE,
default.profile)로 고른다. 지정하지 않으면 프로필 default(default.* 값)를 쓴다.

--agent 플래그를 주면 항상 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.ga4-cli/config.yaml)")
	cmd.PersistentFlags().String("profile", "", "연결 프로필 이름 (기본값: GA4_CLI_PROFILE → default.profile → default)")
	cmd.PersistentFlags().String("credentials-file", "", "서비스 계정 JSON 키 경로 (config 오버라이드, 비면 ADC)")
	cmd.PersistentFlags().String("property", "", "GA4 속성 ID (123456789 또는 properties/123456789, config 오버라이드)")
	cmd.PersistentFlags().Bool("json", false, "JSON 형식으로 출력")
	cmd.PersistentFlags().Bool("yaml", false, "YAML 형식으로 출력")
	cmd.PersistentFlags().Bool("no-color", false, "컬러 출력 비활성화")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력)")

	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(auth.NewCommand())
	cmd.AddCommand(configcmd.NewCommand())
	cmd.AddCommand(account.NewCommand())
	cmd.AddCommand(property.NewCommand())
	cmd.AddCommand(metadata.NewCommand())
	cmd.AddCommand(report.NewCommand())

	return cmd
}
