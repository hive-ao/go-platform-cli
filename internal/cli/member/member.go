// @author Seok Kyun. Choi.
// @since 2026-07-04
package member

import "github.com/spf13/cobra"

// NewCommand returns the `member` command with its me/list/get/search
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "member",
		Short: "회원 정보를 조회한다",
	}

	cmd.AddCommand(newMeCmd(), newListCmd(), newGetCmd(), newProjectListCmd(), newSearchCmd())

	return cmd
}
