// @author Seok Kyun. Choi.
// @since 2026-10-10
package coverage

import (
	"context"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/cliutil"
)

// NewCommand returns the `coverage` command with its files and lines subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "coverage", Short: "테스트 커버리지가 낮은 파일과 미커버 줄을 조회한다"}
	cmd.AddCommand(newFilesCmd(), newLinesCmd())
	return cmd
}

// filesResult is the human/JSON/YAML view of `coverage files`.
type filesResult struct {
	Files []sonarqube.CoverageFile `json:"files" yaml:"files"`
}

// Header implements output.Tabler.
func (r filesResult) Header() []string {
	return []string{"UNCOVERED", "TO_COVER", "COVERAGE", "KEY"}
}

// Rows implements output.Tabler.
func (r filesResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Files))
	for _, f := range r.Files {
		rows = append(rows, []string{
			strconv.Itoa(f.UncoveredLines), strconv.Itoa(f.LinesToCover),
			strconv.FormatFloat(f.Coverage, 'f', 1, 64), f.Key,
		})
	}
	return rows
}

func newFilesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "files <project>",
		Short: "미커버 줄이 많은 파일 순으로 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			newCode, _ := cmd.Flags().GetBool("new-code")
			limit, _ := cmd.Flags().GetInt("limit")
			scope := cliutil.Scope(cmd)
			return cliutil.Run(cmd, func(ctx context.Context, c *sonarqube.Client) (any, *cliutil.Meta, error) {
				files, err := c.ListCoverageFiles(ctx, sonarqube.CoverageFilesOptions{
					Project: args[0], Scope: scope, NewCode: newCode, Limit: limit,
				})
				if err != nil {
					return nil, nil, err
				}
				if files == nil {
					files = []sonarqube.CoverageFile{}
				}
				return filesResult{Files: files}, &cliutil.Meta{Total: len(files)}, nil
			})
		},
	}
	cliutil.AddScopeFlags(cmd)
	cmd.Flags().Bool("new-code", false, "새 코드 기간의 미커버 줄 기준")
	cmd.Flags().Int("limit", 20, "최대 개수 (기본 20, 최대 500)")
	return cmd
}

// linesResult is the human/JSON/YAML view of `coverage lines`.
type linesResult struct {
	File  string                    `json:"file" yaml:"file"`
	Lines []sonarqube.UncoveredLine `json:"lines" yaml:"lines"`
}

// Header implements output.Tabler.
func (r linesResult) Header() []string { return []string{"LINE", "NEW_CODE"} }

// Rows implements output.Tabler.
func (r linesResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Lines))
	for _, l := range r.Lines {
		rows = append(rows, []string{strconv.Itoa(l.Line), strconv.FormatBool(l.IsNew)})
	}
	return rows
}

func newLinesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lines <fileKey>",
		Short: "파일의 미커버 줄 번호를 조회한다 (소스 본문은 싣지 않는다)",
		Long: `테스트가 한 번도 실행하지 않은 줄 번호와 새 코드 여부를 돌려준다. 소스 본문은 싣지 않으므로
줄 번호로 로컬 파일을 읽는다. fileKey는 'coverage files'의 KEY(예: my-project:src/Foo.java)다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			from, _ := cmd.Flags().GetInt("from")
			to, _ := cmd.Flags().GetInt("to")
			scope := cliutil.Scope(cmd)
			return cliutil.Run(cmd, func(ctx context.Context, c *sonarqube.Client) (any, *cliutil.Meta, error) {
				lines, err := c.UncoveredLines(ctx, args[0], sonarqube.LinesOptions{Scope: scope, From: from, To: to})
				if err != nil {
					return nil, nil, err
				}
				if lines == nil {
					lines = []sonarqube.UncoveredLine{}
				}
				return linesResult{File: args[0], Lines: lines}, &cliutil.Meta{Total: len(lines)}, nil
			})
		},
	}
	cliutil.AddScopeFlags(cmd)
	cmd.Flags().Int("from", 0, "시작 줄 (1부터, 0이면 처음)")
	cmd.Flags().Int("to", 0, "끝 줄 (0이면 끝까지)")
	return cmd
}
