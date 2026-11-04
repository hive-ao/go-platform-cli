// @author Seok Kyun. Choi.
// @since 2026-10-24
package variable

import (
	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "저장소 변수 목록(이름·값·수정 시각)을 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			opts := &github.ListOptions{PerPage: 30}
			results := variableListResult{}
			for {
				vars, resp, err := client.Actions.ListRepoVariables(cmd.Context(), owner, name, opts)
				if err != nil {
					return err
				}
				for _, v := range vars.Variables {
					results = append(results, newVariableResult(v))
				}
				if resp.NextPage == 0 {
					break
				}
				opts.Page = resp.NextPage
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, results, nil)
		},
	}
}
