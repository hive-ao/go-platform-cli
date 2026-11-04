// @author Seok Kyun. Choi.
// @since 2026-08-23
package alert

import "github.com/spf13/cobra"

// NewCommand returns the `alert` command with its rule/contact-point/
// policy/firing subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "alert",
		Short: "Grafana 알림 규칙·컨택트 포인트·라우팅·발화 상태를 조회한다",
	}

	cmd.AddCommand(newRuleCmd(), newContactPointCmd(), newPolicyCmd(), newFiringCmd())

	return cmd
}
