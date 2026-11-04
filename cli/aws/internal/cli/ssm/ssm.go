// @author Seok Kyun. Choi.
// @since 2026-10-09
package ssm

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// NewCommand returns the `ssm` command group. Parameter values are never
// returned — only name, type, version and modification time.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "ssm", Short: "SSM 파라미터 메타데이터를 조회한다 (값은 반환하지 않는다)"}
	cmd.AddCommand(newListCmd())
	return cmd
}

type listResult struct {
	Parameters []awscli.SSMParameter `json:"parameters"`
}

// Header implements output.Tabler.
func (r listResult) Header() []string { return []string{"NAME", "TYPE", "VERSION", "TIER", "MODIFIED"} }

// Rows implements output.Tabler.
func (r listResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Parameters))
	for _, p := range r.Parameters {
		rows = append(rows, []string{p.Name, p.Type, fmt.Sprint(p.Version), p.Tier, cliutil.Time(p.LastModified)})
	}
	return rows
}

func newListCmd() *cobra.Command {
	var path string
	var limit int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "파라미터 이름·타입·수정 시각 (기본 50건, 최대 500)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				list, err := c.ListSSMParameters(ctx, path, limit)
				if err != nil {
					return nil, nil, err
				}
				if list == nil {
					list = []awscli.SSMParameter{}
				}
				return listResult{list}, &cliutil.Meta{Total: len(list)}, nil
			})
		},
	}
	cmd.Flags().StringVar(&path, "path", "", "파라미터 경로 접두사 (예: /app/prod/)")
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 건수 (기본 50, 최대 500)")
	return cmd
}
