// @author Seok Kyun. Choi.
// @since 2026-07-04
package tag

import "github.com/spf13/cobra"

// NewCommand returns the `tag` command with its list/get/create/update/
// delete/group subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tag",
		Short: "프로젝트 태그를 조회·생성한다",
	}

	cmd.AddCommand(newListCmd(), newGetCmd(), newCreateCmd(), newUpdateCmd(), newDeleteCmd(), newGroupCmd())

	return cmd
}
