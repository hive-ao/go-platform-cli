// @author Seok Kyun. Choi.
// @since 2026-08-23
package cluster

import "github.com/spf13/cobra"

// NewCommand returns the `cluster` command with its info subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cluster",
		Short: "Kafka 클러스터 정보를 조회한다",
	}

	cmd.AddCommand(newInfoCmd())

	return cmd
}
