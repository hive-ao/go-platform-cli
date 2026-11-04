// @author Seok Kyun. Choi.
// @since 2026-08-23
package user

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "워크스페이스 사용자 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}

			users, err := client.ListUsers()
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newUserListResult(users), nil)
		},
	}
}
