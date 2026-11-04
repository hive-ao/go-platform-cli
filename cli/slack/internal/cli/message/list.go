// @author Seok Kyun. Choi.
// @since 2026-08-23
package message

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <channel>",
		Short: "채널 최근 메시지를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}

			limit, _ := cmd.Flags().GetInt("limit")

			messages, err := client.ListMessages(args[0], limit)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.NewMessageListResult(messages), nil)
		},
	}

	cmd.Flags().Int("limit", 20, "최대 조회 개수")

	return cmd
}
