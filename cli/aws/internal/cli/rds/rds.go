// @author Seok Kyun. Choi.
// @since 2026-10-09
package rds

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// NewCommand returns the `rds` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "rds", Short: "RDS 인스턴스를 조회한다"}
	cmd.AddCommand(newListCmd())
	return cmd
}

type listResult struct {
	Instances []awscli.RDSInstance `json:"instances"`
}

// Header implements output.Tabler.
func (r listResult) Header() []string {
	return []string{"ID", "ENGINE", "VERSION", "CLASS", "STATUS", "ENDPOINT", "MULTI_AZ", "STORAGE_GB", "ZONE"}
}

// Rows implements output.Tabler.
func (r listResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Instances))
	for _, i := range r.Instances {
		ep := i.Endpoint
		if ep != "" && i.Port != 0 {
			ep = fmt.Sprintf("%s:%d", ep, i.Port)
		}
		rows = append(rows, []string{i.ID, i.Engine, i.EngineVersion, i.Class, i.Status, ep,
			fmt.Sprint(i.MultiAZ), fmt.Sprint(i.StorageGB), i.Zone})
	}
	return rows
}

func newListCmd() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "DB 인스턴스 목록 (기본 50건, 최대 500)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				list, err := c.ListRDSInstances(ctx, limit)
				if err != nil {
					return nil, nil, err
				}
				if list == nil {
					list = []awscli.RDSInstance{}
				}
				return listResult{list}, &cliutil.Meta{Total: len(list)}, nil
			})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 건수 (기본 50, 최대 500)")
	return cmd
}
