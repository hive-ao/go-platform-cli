// @author Seok Kyun. Choi.
// @since 2026-07-03
package post

import "github.com/spf13/cobra"

// NewCommand returns the `post` command with its list/get/create/update/
// delete/tag/workflow/done subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "post",
		Short: "두레이 업무(포스트)를 조회·등록·수정한다",
	}

	cmd.AddCommand(newListCmd(), newGetCmd(), newCreateCmd(), newUpdateCmd(), newDeleteCmd(), newTagCmd(), newWorkflowCmd(), newDoneCmd())

	return cmd
}
