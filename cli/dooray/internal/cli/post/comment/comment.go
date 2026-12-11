// @author Seok Kyun. Choi.
// @since 2026-07-04
package comment

import "github.com/spf13/cobra"

// NewCommand returns the `post comment` command with its list/get/create/
// update/delete subcommands. It is nested under `post` (not a top-level
// `comment` package) because Dooray's comment resource is always a
// sub-resource of a specific post — a comment ID alone is meaningless
// without the post it belongs to.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "업무 댓글을 조회·등록·수정·삭제한다",
	}

	cmd.AddCommand(newListCmd(), newGetCmd(), newCreateCmd(), newUpdateCmd(), newDeleteCmd())

	return cmd
}
