// @author Seok Kyun. Choi.
// @since 2026-07-12
package repo

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "저장소 목록을 조회한다 (--org/--user 생략 시 인증된 사용자 자신의 저장소)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			org, _ := flags.GetString("org")
			user, _ := flags.GetString("user")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			repos, resp, err := api.ListRepos(cmd.Context(), client, api.ListReposInput{
				Org:     org,
				User:    user,
				Page:    page,
				PerPage: perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Page: resp.NextPage, PerPage: perPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newRepoListResult(repos), meta)
		},
	}

	cmd.Flags().String("org", "", "조직 저장소 목록 조회")
	cmd.Flags().String("user", "", "사용자 저장소 목록 조회")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}
