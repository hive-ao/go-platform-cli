// @author Seok Kyun. Choi.
// @since 2026-08-23
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/cluster"
	configcmd "github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/group"
	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/message"
	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/topic"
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
		Use:           "kafka-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "Kafka 클러스터·토픽·컨슈머 그룹을 조회하는 CLI",
		Long: `kafka-cli는 go-integrations-sdk/pkg/kafka(조회 전용 클라이언트) 위에 얹은 CLI로,
Kafka 클러스터·토픽·컨슈머 그룹을 터미널에서 조회한다.

produce·토픽 생성/삭제/설정 변경·오프셋 커밋 등 운영에 영향을 주는 기능은 제공하지 않는다 —
내부적으로 쓰는 SDK 자체가 조회 전용이기 때문이다. message peek도 컨슈머 그룹에 절대
join하지 않는다 — 운영 컨슈머의 오프셋을 건드릴 방법이 없다.

이 CLI는 bootstrap 서버 주소에 직접 접속한다 — 터널·프록시는 다루지 않는다. bastion 경유
접속이 필요하면 미리 접속 가능하게 만든 뒤 그 주소를 --bootstrap-servers로 넘긴다.

설정은 --config 플래그로 지정하거나 기본값 ~/.kafka-cli/config.yaml을 사용하며,
CLI 플래그 > 환경변수(KAFKA_CLI_*) > config.yaml 순으로 병합된다.
클러스터가 여럿이면 config.yaml의 profiles.<이름>에 나눠 적고 --profile로 고른다.

--agent 플래그를 주면 항상 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.kafka-cli/config.yaml)")
	cmd.PersistentFlags().String("profile", "", "연결 프로필 이름 (기본값: KAFKA_CLI_PROFILE → default.profile → default)")
	cmd.PersistentFlags().StringSlice("bootstrap-servers", nil, "Kafka bootstrap 서버 주소, 쉼표 구분 (config 오버라이드)")
	cmd.PersistentFlags().String("client-id", "", "클라이언트 ID (config 오버라이드)")
	cmd.PersistentFlags().Bool("json", false, "JSON 형식으로 출력")
	cmd.PersistentFlags().Bool("yaml", false, "YAML 형식으로 출력")
	cmd.PersistentFlags().Bool("no-color", false, "컬러 출력 비활성화")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력)")

	cmd.AddCommand(configcmd.NewCommand())
	cmd.AddCommand(cluster.NewCommand())
	cmd.AddCommand(topic.NewCommand())
	cmd.AddCommand(group.NewCommand())
	cmd.AddCommand(message.NewCommand())

	return cmd
}
