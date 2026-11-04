// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <number>",
		Short: "Pull Request 상세 정보를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			number, err := parseNumber("PR 번호", args[0])
			if err != nil {
				return err
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			p, err := api.GetPullRequest(cmd.Context(), client, owner, name, number)
			if err != nil {
				return err
			}

			result := newPRResult(p, owner+"/"+name, cfg.Output.DateFormat)
			result.Body = p.GetBody()

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}
}
