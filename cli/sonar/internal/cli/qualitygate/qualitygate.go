// @author Seok Kyun. Choi.
// @since 2026-10-10
package qualitygate

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/cliutil"
)

// NewCommand returns the `qualitygate` command with its status subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "qualitygate", Short: "품질 게이트를 조회한다"}
	cmd.AddCommand(newStatusCmd())
	return cmd
}

// statusResult is the human/JSON/YAML view of `qualitygate status`. Its
// table has one row per failed condition.
type statusResult struct {
	*sonarqube.QualityGateStatus
}

// Header implements output.Tabler.
func (r statusResult) Header() []string {
	return []string{"GATE", "METRIC", "CONDITION", "THRESHOLD", "ACTUAL"}
}

// Rows implements output.Tabler.
func (r statusResult) Rows() [][]string {
	if len(r.Failed) == 0 {
		return [][]string{{r.Status, "", "", "", ""}}
	}
	rows := make([][]string, 0, len(r.Failed))
	for _, f := range r.Failed {
		rows = append(rows, []string{r.Status, f.Metric, f.Status, f.Comparator + " " + f.ErrorThreshold, f.ActualValue})
	}
	return rows
}

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status <project>",
		Short: "품질 게이트 상태와 실패한 조건(지표·기준값·실제값)을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			scope := cliutil.Scope(cmd)
			return cliutil.Run(cmd, func(ctx context.Context, c *sonarqube.Client) (any, *cliutil.Meta, error) {
				st, err := c.GetQualityGateStatus(ctx, args[0], scope)
				if err != nil {
					return nil, nil, err
				}
				if st.Failed == nil {
					st.Failed = []sonarqube.Condition{}
				}
				return statusResult{st}, nil, nil
			})
		},
	}
	cliutil.AddScopeFlags(cmd)
	return cmd
}
