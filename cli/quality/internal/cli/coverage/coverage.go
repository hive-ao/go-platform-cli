// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"fmt"

	"github.com/spf13/cobra"

	sdk "github.com/hive-ao/go-integrations-sdk/pkg/coverage"
	"github.com/hive-ao/go-platform-cli/cli/quality/internal/cli/cliutil"
)

// NewCommand returns the `coverage` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "coverage",
		Short: "커버리지 보고서 조회 (summary · uncovered)",
	}
	cmd.PersistentFlags().String("path", ".", "저장소 루트(또는 그 하위 디렉터리)")
	cmd.PersistentFlags().StringArray("report", nil, "커버리지 보고서 경로 (여러 번 지정 가능, 비면 흔한 위치를 찾는다)")
	cmd.PersistentFlags().String("format", "", "형식 강제: jacoco | cobertura | lcov | go (비면 내용으로 판별)")
	cmd.PersistentFlags().Int("limit", 50, "출력할 최대 파일 수")
	cmd.AddCommand(newSummaryCmd(), newUncoveredCmd())
	return cmd
}

// emitJSON writes the machine-readable result: the agent envelope with
// --agent, the bare payload otherwise.
func emitJSON(cmd *cobra.Command, in *inputs, v any) error {
	if in.agent {
		return cliutil.WriteAgentResult(cmd.OutOrStdout(), v)
	}
	return cliutil.Encode(cmd.OutOrStdout(), v)
}

func newSummaryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "summary",
		Short: "전체·파일별 줄 커버리지(낮은 순)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			in, err := readInputs(cmd)
			if err != nil {
				return err
			}
			rep, err := in.load()
			if err != nil {
				return err
			}
			sum := rep.Summary()
			total := len(sum.Files)
			if len(sum.Files) > in.limit {
				sum.Files = sum.Files[:in.limit]
			}
			out := cmd.OutOrStdout()
			if in.json || in.agent {
				return emitJSON(cmd, in, map[string]any{
					"format": rep.Format, "reports": in.reports,
					"executable": sum.Executable, "covered": sum.Covered, "percent": sum.Percent,
					"totalFiles": total, "files": sum.Files,
				})
			}
			fmt.Fprintf(out, "전체 줄 커버리지 %.1f%% (%d/%d줄, 파일 %d개, 형식 %s)\n",
				sum.Percent, sum.Covered, sum.Executable, total, rep.Format)
			for _, f := range sum.Files {
				fmt.Fprintf(out, "%6.1f%%  %d/%d  %s\n", f.Percent, f.Covered, f.Executable, f.Path)
			}
			if total > len(sum.Files) {
				fmt.Fprintf(out, "… 나머지 %d개 파일 생략 (--limit)\n", total-len(sum.Files))
			}
			return nil
		},
	}
}

func newUncoveredCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uncovered",
		Short: "기준 브랜치 대비 바뀐 줄 중 테스트가 실행하지 않은 줄",
		Long: `git diff --unified=0 $(git merge-base <base> HEAD) 한 번으로 커밋된 변경과 미커밋 변경을 함께 얻고,
추적 전 새 파일은 파일 전체를 바뀐 줄로 본다. 바뀐 줄 중 실행 가능한데 실행되지 않은 줄을 파일별 줄 범위로 돌려준다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			in, err := readInputs(cmd)
			if err != nil {
				return err
			}
			rep, err := in.load()
			if err != nil {
				return err
			}
			base, _ := cmd.Flags().GetString("base")
			changed, err := changedLines(in.root, base)
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			res := rep.UncoveredChanges(changed)
			total := len(res.Files)
			if len(res.Files) > in.limit {
				res.Files = res.Files[:in.limit]
			}
			out := cmd.OutOrStdout()
			if in.json || in.agent {
				return emitJSON(cmd, in, map[string]any{
					"base": base, "format": rep.Format, "reports": in.reports,
					"changedExecutable": res.ChangedExecutable, "uncovered": res.Uncovered,
					"coverage": res.Coverage, "totalFiles": total,
					"files": uncoveredView(res.Files), "unmatchedFiles": res.UnmatchedFiles,
				})
			}
			fmt.Fprintf(out, "바뀐 실행 가능 줄 %d개 중 %d개가 실행되지 않음 (커버리지 %.1f%%, 기준 %s)\n",
				res.ChangedExecutable, res.Uncovered, res.Coverage, base)
			for _, f := range res.Files {
				fmt.Fprintf(out, "%s: %s\n", f.Path, f.Ranges)
			}
			if total > len(res.Files) {
				fmt.Fprintf(out, "… 나머지 %d개 파일 생략 (--limit)\n", total-len(res.Files))
			}
			if len(res.UnmatchedFiles) > 0 {
				fmt.Fprintf(out, "보고서에 없는 바뀐 파일 %d개 (테스트 대상이 아니거나 보고서가 낡음)\n", len(res.UnmatchedFiles))
			}
			return nil
		},
	}
	cmd.Flags().String("base", "origin/main", "비교 기준 브랜치/커밋")
	return cmd
}

// uncoveredView drops the per-line list: ranges already carry it and the
// output is meant to stay small.
func uncoveredView(files []sdk.FileChange) []map[string]any {
	out := make([]map[string]any, 0, len(files))
	for _, f := range files {
		out = append(out, map[string]any{
			"path": f.Path, "changedExecutable": f.ChangedExecutable,
			"uncovered": len(f.UncoveredLines), "ranges": f.Ranges,
		})
	}
	return out
}
