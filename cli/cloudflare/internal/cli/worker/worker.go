// @author Seok Kyun. Choi.
// @since 2026-10-09
package worker

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/cloudflare"
)

// NewCommand returns the `worker` command with its list subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "worker", Short: "Workers 스크립트를 조회한다"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "계정의 Workers 스크립트 이름·수정 시각을 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			ws, err := client.ListWorkers(ctx)
			if err != nil {
				return err
			}
			res := cliutil.List[cloudflare.Worker]{
				Key: "workers", Items: ws, Head: []string{"NAME", "CREATED", "MODIFIED"},
				Row: func(w cloudflare.Worker) []string { return []string{w.Name, w.CreatedOn, w.ModifiedOn} },
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, res.Meta())
		},
	})
	return cmd
}
