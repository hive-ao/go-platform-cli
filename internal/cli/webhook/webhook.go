// @author Seok Kyun. Choi.
// @since 2026-07-12
package webhook

import "github.com/spf13/cobra"

// NewCommand returns the `webhook` command with its `apply` subcommand.
// Unlike go-gitlab-cli (which only applies webhooks inside `project
// create`/`update`), this CLI has no `repo update`, so `webhook apply` is
// the only way to (re)apply webhook config after `repo create` — see
// docs/design.md "비자명한 설계 결정".
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhook",
		Short: "저장소 webhook을 선언적으로 등록한다",
	}

	cmd.AddCommand(newApplyCmd())

	return cmd
}
