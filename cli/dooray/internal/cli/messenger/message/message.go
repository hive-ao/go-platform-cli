// @author Seok Kyun. Choi.
// @since 2026-12-11
package message

import "github.com/spf13/cobra"

// NewCommand returns the `messenger message` command with its list
// subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "message",
		Short: "메신저 채널의 메시지를 조회한다",
	}

	cmd.AddCommand(newListCmd())

	return cmd
}
