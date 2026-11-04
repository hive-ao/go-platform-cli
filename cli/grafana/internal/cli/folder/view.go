// @author Seok Kyun. Choi.
// @since 2026-07-19
package folder

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <uid>",
		Short: "폴더 상세 정보를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			f, err := client.GetFolder(args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newFolderResult(f), nil)
		},
	}
}
