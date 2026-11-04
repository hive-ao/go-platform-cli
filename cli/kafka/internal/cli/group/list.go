// @author Seok Kyun. Choi.
// @since 2026-08-23
package group

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/cliutil"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "컨슈머 그룹 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			defer client.Close()

			groups, err := client.ListGroups(context.Background())
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newGroupListResult(groups), nil)
		},
	}
}
