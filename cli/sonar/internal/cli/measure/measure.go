// @author Seok Kyun. Choi.
// @since 2026-10-10
package measure

import (
	"context"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/cliutil"
)

// NewCommand returns the `measure` command with its get subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "measure", Short: "프로젝트 지표(커버리지·버그·중복 등)를 조회한다"}
	cmd.AddCommand(newGetCmd())
	return cmd
}

// getResult is the human/JSON/YAML view of `measure get`.
type getResult struct {
	*sonarqube.ComponentMeasures
}

// Header implements output.Tabler.
func (r getResult) Header() []string { return []string{"METRIC", "VALUE"} }

// Rows implements output.Tabler.
func (r getResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Measures))
	for _, m := range r.Measures {
		rows = append(rows, []string{m.Metric, m.Value})
	}
	return rows
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <project>",
		Short: "프로젝트 지표 값을 조회한다",
		Long: `프로젝트 지표 값을 조회한다. --metrics를 생략하면 기본 지표
(` + strings.Join(sonarqube.DefaultMetrics, ", ") + `)를 가져온다.
new_* 지표는 새 코드 기간 값이다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, _ := cmd.Flags().GetString("metrics")
			var metrics []string
			for _, m := range strings.Split(raw, ",") {
				if m = strings.TrimSpace(m); m != "" {
					metrics = append(metrics, m)
				}
			}
			scope := cliutil.Scope(cmd)
			return cliutil.Run(cmd, func(ctx context.Context, c *sonarqube.Client) (any, *cliutil.Meta, error) {
				m, err := c.GetMeasures(ctx, args[0], scope, metrics)
				if err != nil {
					return nil, nil, err
				}
				return getResult{m}, nil, nil
			})
		},
	}
	cliutil.AddScopeFlags(cmd)
	cmd.Flags().String("metrics", "", "지표 키 (쉼표 구분, 생략 시 기본 지표)")
	return cmd
}
