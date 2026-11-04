// @author Seok Kyun. Choi.
// @since 2026-07-12
package repo

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "GitHub 저장소를 생성한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			org := cliutil.OverrideString(flags, "org", cfg.Repo.DefaultOrg)
			visibility := cliutil.OverrideString(flags, "visibility", cfg.Repo.Visibility)
			description, _ := flags.GetString("description")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			ctx := cmd.Context()
			created, err := api.CreateRepo(ctx, client, api.CreateRepoInput{
				Org:         org,
				Name:        args[0],
				Description: description,
				Private:     visibility == "private",
			})
			if err != nil {
				return err
			}

			if err := applyExtras(ctx, client, created.GetOwner().GetLogin(), created.GetName(), cfg); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newRepoResult(created), nil)
		},
	}

	cmd.Flags().String("org", "", "저장소를 생성할 조직 (기본값: config의 repo.default_org, 비우면 인증된 사용자 소유)")
	cmd.Flags().String("visibility", "", "public | private (기본값: config의 repo.visibility)")
	cmd.Flags().String("description", "", "저장소 설명")

	return cmd
}
