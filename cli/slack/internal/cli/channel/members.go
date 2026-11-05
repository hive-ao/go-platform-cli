// @author Seok Kyun. Choi.
// @since 2026-08-23
package channel

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newMembersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "members <channel>",
		Short: "채널 멤버 ID 목록을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}

			chID, err := cliutil.ResolveChannel(client, args[0])
			if err != nil {
				return err
			}

			members, err := client.ListChannelMembers(chID)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, memberListResult(members), nil)
		},
	}
}
