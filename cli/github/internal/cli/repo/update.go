// @author Seok Kyun. Choi.
// @since 2026-07-12
package repo

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <owner/repo>",
		Short: "GitHub 저장소 설정을 수정한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.ParseOwnerRepo(args[0])
			if err != nil {
				return err
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			in := api.UpdateRepoInput{
				Name:          cliutil.OptionalString(flags, "name"),
				Description:   cliutil.OptionalString(flags, "description"),
				DefaultBranch: cliutil.OptionalString(flags, "default-branch"),
			}
			if visibility := cliutil.OptionalString(flags, "visibility"); visibility != nil {
				private := *visibility == "private"
				in.Private = &private
			}

			ctx := cmd.Context()
			updated, err := api.UpdateRepo(ctx, client, owner, name, in)
			if err != nil {
				return err
			}

			if err := applyExtras(ctx, client, updated.GetOwner().GetLogin(), updated.GetName(), cfg); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newRepoResult(updated), nil)
		},
	}

	cmd.Flags().String("name", "", "저장소 이름 변경")
	cmd.Flags().String("description", "", "저장소 설명 변경")
	cmd.Flags().String("visibility", "", "public | private")
	cmd.Flags().String("default-branch", "", "기본 브랜치 변경")

	return cmd
}
