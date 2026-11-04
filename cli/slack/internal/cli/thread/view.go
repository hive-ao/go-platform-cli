// @author Seok Kyun. Choi.
// @since 2026-08-23
package thread

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <channel> <thread-ts>",
		Short: "스레드 답글을 조회한다 (첫 원소는 스레드의 부모 메시지)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}

			messages, err := client.ListThreadReplies(args[0], args[1])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.NewMessageListResult(messages), nil)
		},
	}
}
