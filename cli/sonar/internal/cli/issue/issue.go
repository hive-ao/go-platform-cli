// @author Seok Kyun. Choi.
// @since 2026-10-10
package issue

import (
	"context"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/cliutil"
)

// NewCommand returns the `issue` command with its list subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "issue", Short: "SonarQube 이슈를 조회한다"}
	cmd.AddCommand(newListCmd())
	return cmd
}

// listResult is the human/JSON/YAML view of `issue list`.
type listResult struct {
	*sonarqube.IssueList
}

// Header implements output.Tabler.
func (r listResult) Header() []string {
	return []string{"SEVERITY", "TYPE", "RULE", "LOCATION", "MESSAGE"}
}

// Rows implements output.Tabler.
func (r listResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Issues))
	for _, i := range r.Issues {
		loc := i.Component
		if i.Line > 0 {
			loc += ":" + strconv.Itoa(i.Line)
		}
		rows = append(rows, []string{i.Severity, i.Type, i.Rule, loc, i.Message})
	}
	return rows
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.ToUpper(strings.TrimSpace(p)); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <project>",
		Short: "미해결 이슈를 조회한다",
		Long: `프로젝트의 미해결 이슈를 조회한다.

--severity는 HIGH·MEDIUM·LOW(10.x 영향도)와 BLOCKER·CRITICAL·MAJOR·MINOR·INFO(옛 심각도)를
쉼표로 받는다. --type은 BUG·VULNERABILITY·CODE_SMELL. --file은 프로젝트 안 파일 경로 하나.
응답의 total은 서버의 전체 일치 수, truncated는 --limit로 잘렸는지다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			f := cmd.Flags()
			newCode, _ := f.GetBool("new-code")
			sev, _ := f.GetString("severity")
			typ, _ := f.GetString("type")
			file, _ := f.GetString("file")
			limit, _ := f.GetInt("limit")
			scope := cliutil.Scope(cmd)
			return cliutil.Run(cmd, func(ctx context.Context, c *sonarqube.Client) (any, *cliutil.Meta, error) {
				list, err := c.ListIssues(ctx, sonarqube.IssuesOptions{
					Project: args[0], Scope: scope, NewCode: newCode,
					Severities: splitCSV(sev), Types: splitCSV(typ), File: file, Limit: limit,
				})
				if err != nil {
					return nil, nil, err
				}
				if list.Issues == nil {
					list.Issues = []sonarqube.Issue{}
				}
				return listResult{list}, &cliutil.Meta{Total: list.Total, Truncated: list.Truncated}, nil
			})
		},
	}
	cliutil.AddScopeFlags(cmd)
	cmd.Flags().Bool("new-code", false, "새 코드 기간의 이슈만")
	cmd.Flags().String("severity", "", "심각도 필터 (쉼표 구분)")
	cmd.Flags().String("type", "", "유형 필터 (BUG,VULNERABILITY,CODE_SMELL)")
	cmd.Flags().String("file", "", "파일 경로 하나로 제한")
	cmd.Flags().Int("limit", 50, "최대 개수 (기본 50, 최대 500)")
	return cmd
}
