// @author Seok Kyun. Choi.
// @since 2026-10-18
package codedeploy

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// NewCommand returns the `codedeploy` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "codedeploy", Short: "CodeDeploy 배포를 조회한다"}
	cmd.AddCommand(newDeploymentsCmd())
	return cmd
}

type deploymentsResult struct {
	Deployments []awscli.CodeDeployDeployment `json:"deployments"`
}

// Header implements output.Tabler.
func (r deploymentsResult) Header() []string {
	return []string{"DEPLOYMENT", "STATUS", "CREATED", "COMPLETED", "CREATOR", "REVISION", "ERROR"}
}

// Rows implements output.Tabler.
func (r deploymentsResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Deployments))
	for _, d := range r.Deployments {
		created, completed := "", ""
		if d.CreateTime != nil {
			created = cliutil.Time(*d.CreateTime)
		}
		if d.CompleteTime != nil {
			completed = cliutil.Time(*d.CompleteTime)
		}
		errText := d.ErrorCode
		if d.ErrorMessage != "" {
			errText += ": " + d.ErrorMessage
		}
		rows = append(rows, []string{d.ID, d.Status, created, completed, d.Creator, d.Revision, errText})
	}
	return rows
}

func newDeploymentsCmd() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "deployments <app> <group>",
		Short: "배포 그룹의 최근 배포 — 상태·시각·생성 주체·리비전·오류 (최신 순)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				list, err := c.ListCodeDeployDeployments(ctx, args[0], args[1], limit)
				if err != nil {
					return nil, nil, err
				}
				if list == nil {
					list = []awscli.CodeDeployDeployment{}
				}
				return deploymentsResult{list}, &cliutil.Meta{Total: len(list)}, nil
			})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 건수 (기본 10, 최대 100)")
	return cmd
}
