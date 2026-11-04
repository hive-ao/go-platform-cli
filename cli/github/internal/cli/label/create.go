// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "라벨을 생성한다",
		Args:  cobra.NoArgs,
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
			name, _ := flags.GetString("name")
			color, _ := flags.GetString("color")
			description, _ := flags.GetString("description")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			created, err := api.CreateLabel(cmd.Context(), client, api.CreateLabelInput{
				Owner:       owner,
				Repo:        repo,
				Name:        name,
				Color:       color,
				Description: description,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newLabelResult(created), nil)
		},
	}

	cmd.Flags().String("name", "", "라벨 이름 (필수)")
	cmd.Flags().String("color", "", "라벨 색상, # 없이 6자리 hex (필수)")
	cmd.Flags().String("description", "", "라벨 설명")

	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("color")

	return cmd
}
