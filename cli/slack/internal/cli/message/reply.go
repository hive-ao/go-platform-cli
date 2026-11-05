// @author Seok Kyun. Choi.
// @since 2026-08-23
package message

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newReplyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reply <channel> <thread-ts>",
		Short: "스레드에 답글을 전송한다 (전송 후 취소할 수 없음)",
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
			code, _ := cmd.Flags().GetBool("code")
			if text == "" {
				return errRequiredText
			}

			ts, err := client.PostReply(chID, args[1], text, code)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, sentResult{Timestamp: ts}, nil)
		},
	}

	cmd.Flags().String("text", "", "답글 본문 (필수)")
	cmd.Flags().Bool("code", false, "코드블록으로 감싸서 전송")

	return cmd
}
