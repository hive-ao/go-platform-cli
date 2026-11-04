// @author Seok Kyun. Choi.
// @since 2026-08-23
package group

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/cliutil"
)

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <id>",
		Short: "컨슈머 그룹의 멤버·상태·파티션별 lag를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			defer client.Close()

			detail, err := client.DescribeGroup(context.Background(), args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newGroupViewResult(detail), nil)
		},
	}
}
