// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <name>",
		Short: "라벨을 수정한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, repo, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			in := api.UpdateLabelInput{
				NewName:     cliutil.OptionalString(flags, "new-name"),
				Color:       cliutil.OptionalString(flags, "color"),
				Description: cliutil.OptionalString(flags, "description"),
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			updated, err := api.UpdateLabel(cmd.Context(), client, owner, repo, args[0], in)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newLabelResult(updated), nil)
		},
	}

	cmd.Flags().String("new-name", "", "라벨 이름 변경")
	cmd.Flags().String("color", "", "라벨 색상 변경, # 없이 6자리 hex")
	cmd.Flags().String("description", "", "라벨 설명 변경")

	return cmd
}
