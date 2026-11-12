// @author Seok Kyun. Choi.
// @since 2026-07-19
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/alert"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/annotation"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	configcmd "github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/dashboard"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/datasource"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/folder"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/loki"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/prometheus"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/tempo"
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
		Use:           "grafana-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "Grafana 대시보드·폴더·데이터소스·Loki·Prometheus·Alerting·Annotations·Tempo를 조회하는 CLI",
		Long: `grafana-cli는 go-integrations-sdk/pkg/grafana(조회 전용 클라이언트) 위에 얹은 CLI로,
Grafana 대시보드·폴더·데이터소스, Loki 로그, Prometheus 메트릭, 알림 규칙·컨택트 포인트·
라우팅·발화 상태, annotation, Tempo 트레이스를 터미널에서 조회한다.

쓰기·삭제, 알림 규칙/컨택트 포인트/라우팅 변경 등 운영에 영향을 주는 기능은 제공하지
않는다 — 내부적으로 쓰는 SDK 자체가 조회 전용이기 때문이다.

설정은 --config 플래그로 지정하거나 기본값 ~/.grafana-cli/config.yaml을 사용하며,
CLI 플래그 > 환경변수(GRAFANA_CLI_*) > config.yaml 순으로 병합된다.
Grafana 인스턴스·조직이 여럿이면 profiles.<이름>에 host·token을 두고 --profile로 고른다.

--agent 플래그를 주면 항상 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.grafana-cli/config.yaml)")
	cmd.PersistentFlags().String("profile", "", "연결 프로필 이름 (기본값: GRAFANA_CLI_PROFILE → default.profile → default)")
	cmd.PersistentFlags().String("host", "", "Grafana 호스트 URL (config 오버라이드)")
	cmd.PersistentFlags().String("token", "", "서비스 계정 토큰 (config 오버라이드)")
	cmd.PersistentFlags().Bool("json", false, "JSON 형식으로 출력")
	cmd.PersistentFlags().Bool("yaml", false, "YAML 형식으로 출력")
	cmd.PersistentFlags().Bool("no-color", false, "컬러 출력 비활성화")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력)")
	cmd.PersistentFlags().Bool("debug", false, "HTTP 요청/응답 디버그 출력")

	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(configcmd.NewCommand())
	cmd.AddCommand(dashboard.NewCommand())
	cmd.AddCommand(folder.NewCommand())
	cmd.AddCommand(datasource.NewCommand())
	cmd.AddCommand(loki.NewCommand())
	cmd.AddCommand(prometheus.NewCommand())
	cmd.AddCommand(alert.NewCommand())
	cmd.AddCommand(annotation.NewCommand())
	cmd.AddCommand(tempo.NewCommand())

	return cmd
}
