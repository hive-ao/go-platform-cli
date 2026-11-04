// @author Seok Kyun. Choi.
// @since 2026-08-23
package message

import "github.com/spf13/cobra"

// NewCommand returns the `message` command with its list/send/reply/update
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "message",
		Short: "Slack 메시지를 조회·전송한다",
	}

	cmd.AddCommand(newListCmd(), newSendCmd(), newReplyCmd(), newUpdateCmd())

	return cmd
}

// sentResult is the human/JSON/YAML view of a send/reply/update result —
// just the message timestamp, which the caller needs for a later Reply or
// Update call.
type sentResult struct {
	Timestamp string `json:"timestamp" yaml:"timestamp"`
}
