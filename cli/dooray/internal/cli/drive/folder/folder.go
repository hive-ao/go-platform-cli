// @author Seok Kyun. Choi.
// @since 2026-09-08
package folder

import "github.com/spf13/cobra"

// NewCommand returns the `drive folder` command with its create subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "folder",
		Short: "드라이브 폴더를 생성한다",
	}

	cmd.AddCommand(newCreateCmd())

	return cmd
}
