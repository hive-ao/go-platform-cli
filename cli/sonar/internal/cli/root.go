// @author Seok Kyun. Choi.
// @since 2026-10-10
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/cliutil"
	configcmd "github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/coverage"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/issue"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/measure"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/project"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/qualitygate"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/rule"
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
		Use:           "sonar-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "SonarQube(Server·Cloud) 분석 결과를 조회하는 CLI",
		Long: `sonar-cli는 go-integrations-sdk/pkg/sonarqube(조회 전용 클라이언트) 위에 얹은 CLI로,
품질 게이트·이슈·커버리지·지표·규칙을 터미널에서 조회한다. 자체 설치형(Server)과
SonarQube Cloud(sonarcloud.io, sonarqube.us)를 같은 명령으로 쓴다.

이슈 상태 변경·프로젝트 생성 같은 쓰기 기능은 제공하지 않는다.

설정은 --config 플래그로 지정하거나 기본값 ~/.sonar-cli/config.yaml을 사용한다.
프로필(default, profiles.<이름>)을 --profile로 고르고, 값은
CLI 플래그 > 환경변수(SONAR_CLI_*) > 프로필 순으로 병합된다. 토큰은 설정 파일·환경변수에만 둔다.

--agent 플래그를 주면 항상 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	pf := cmd.PersistentFlags()
	pf.String("config", "", "설정 파일 경로 (기본값: ~/.sonar-cli/config.yaml)")
	pf.String("profile", "", "프로필 이름 (기본값: default, 환경변수 SONAR_CLI_PROFILE)")
	pf.String("url", "", "SonarQube URL (프로필 오버라이드)")
	pf.String("type", "", "배포형 server|cloud (프로필 오버라이드, 비면 URL로 판별)")
	pf.String("organization", "", "Cloud 조직 키 (프로필 오버라이드)")
	pf.Bool("json", false, "JSON 형식으로 출력")
	pf.Bool("yaml", false, "YAML 형식으로 출력")
	pf.Bool("no-color", false, "컬러 출력 비활성화")
	pf.Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력)")

	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(configcmd.NewCommand())
	cmd.AddCommand(project.NewCommand())
	cmd.AddCommand(qualitygate.NewCommand())
	cmd.AddCommand(issue.NewCommand())
	cmd.AddCommand(measure.NewCommand())
	cmd.AddCommand(coverage.NewCommand())
	cmd.AddCommand(rule.NewCommand())

	return cmd
}
