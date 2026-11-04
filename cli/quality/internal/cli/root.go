// @author Seok Kyun. Choi.
// @since 2026-10-09
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/quality/internal/cli/cliutil"
	covcmd "github.com/hive-ao/go-platform-cli/cli/quality/internal/cli/coverage"
)

// Execute runs the root command and returns the process exit code.
func Execute() int {
	if err := newRootCmd().Execute(); err != nil {
		if cliutil.ResolveAgent(os.Args[1:]) {
			cliutil.PrintAgentError(os.Stdout, err)
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		return cliutil.ExitCode(err)
	}
	return 0
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "quality-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "테스트 커버리지 보고서를 읽어 테스트가 안 지나간 줄을 알려 주는 CLI",
		Long: `quality-cli는 프로젝트 빌드가 만든 커버리지 보고서(JaCoCo XML·Cobertura XML·lcov·Go coverprofile)를
읽어 요약하거나, 기준 브랜치 대비 바뀐 줄 중 테스트가 실행하지 않은 줄을 알려 준다.

테스트를 실행하지 않는다 — 보고서는 먼저 만든다
(예: ./gradlew test jacocoTestReport, go test -coverprofile=cover.out ./..., vitest --coverage).`,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	cliutil.AddFlags(cmd)
	cmd.AddCommand(covcmd.NewCommand())
	return cmd
}
