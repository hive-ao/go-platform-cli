// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package cli builds docker-cli's command tree.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/docker/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/docker/internal/runner"
)

// Execute runs the root command with the process arguments and returns the
// exit code.
func Execute() int {
	return Run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
}

// Run runs the root command with args and returns the exit code. In agent
// mode (--agent) results and errors go to stdout as JSON; otherwise errors go
// to stderr as one line.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cmd := newRootCmd()
	cmd.SetArgs(args)
	cmd.SetIn(stdin)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)

	err := cmd.ExecuteContext(ctx)
	if err == nil {
		return 0
	}
	if cliutil.ResolveAgentMode(args) {
		cliutil.PrintAgentError(stdout, err)
	} else {
		fmt.Fprintln(stderr, err)
	}
	return cliutil.ExitCode(err)
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "docker-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "설치된 docker를 감싸 결과를 JSON으로 돌려주는 CLI",
		Long: `docker-cli는 설치된 docker 바이너리를 감싼다. 정해 둔 하위 명령만 받고(임의 명령 전달 없음),
docker의 --format '{{json .}}' 출력을 구조화된 JSON으로 바꿔 --agent 봉투에 담는다.

되돌릴 수 없는 명령(rm·rmi·kill·push·prune류·volume rm·network rm·compose rm·
compose down --volumes)은 기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의
docker-cli 목록에 명령 경로(예: "rm", "system prune", "compose down --volumes")를 넣어야
열린다. 열려도 확인 프롬프트가 있다(--yes·--agent면 생략).

docker 바이너리: --docker-bin > ` + runner.EnvBin + ` > PATH의 docker.
DOCKER_HOST·DOCKER_CONTEXT 등 docker 환경변수는 그대로 docker에 넘어간다.

--agent를 주면 결과와 오류를 항상 JSON으로 stdout에 쓴다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (결과·오류를 JSON으로 stdout에 출력, 확인 프롬프트 없음)")
	cmd.PersistentFlags().Bool("json", false, "결과를 JSON으로 출력 (--agent면 늘 JSON 봉투)")
	cmd.PersistentFlags().String("docker-bin", "", "docker 바이너리 경로 (기본값: "+runner.EnvBin+" → PATH의 docker)")

	cmd.AddCommand(readCommands()...)
	cmd.AddCommand(writeCommands()...)
	cmd.AddCommand(guardedCommands()...)
	cmd.AddCommand(newNetworkCmd(), newVolumeCmd(), newComposeCmd(), newSystemCmd(),
		newImageCmd(), newContainerCmd(), newBuilderCmd())

	return cmd
}
