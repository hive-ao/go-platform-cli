// @author Seok Kyun. Choi.
// @since 2026-10-24
package actions

import "github.com/spf13/cobra"

// NewCommand returns the `actions` command for repository-level GitHub
// Actions settings.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "actions",
		Short: "GitHub Actions 저장소 설정을 조회·수정한다",
	}

	cmd.AddCommand(newPermissionCmd())

	return cmd
}
