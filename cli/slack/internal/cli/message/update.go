// @author Seok Kyun. Choi.
// @since 2026-08-23
package message

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <channel> <timestamp>",
		Short: "기존 메시지의 본문을 수정한다",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}

			chID, err := cliutil.ResolveChannel(client, args[0])
			if err != nil {
				return err
			}

			text, _ := cmd.Flags().GetString("text")
			if text == "" {
				return errRequiredText
			}

			if err := client.UpdateMessage(chID, args[1], text); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, sentResult{Timestamp: args[1]}, nil)
		},
	}

	cmd.Flags().String("text", "", "새 본문 (필수)")

	return cmd
}
