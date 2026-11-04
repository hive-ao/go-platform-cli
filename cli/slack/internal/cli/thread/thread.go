// @author Seok Kyun. Choi.
// @since 2026-08-23
package thread

import "github.com/spf13/cobra"

// NewCommand returns the `thread` command with its view subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "thread",
		Short: "Slack 스레드를 조회한다",
	}

	cmd.AddCommand(newViewCmd())

	return cmd
}
