// @author Seok Kyun. Choi.
// @since 2026-07-26
package milestone

import "github.com/spf13/cobra"

// NewCommand returns the `milestone` command for Dooray project stages.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "milestone", Short: "프로젝트 단계(마일스톤)를 관리한다"}
	cmd.AddCommand(newListCmd(), newGetCmd(), newCreateCmd(), newUpdateCmd())
	return cmd
}
