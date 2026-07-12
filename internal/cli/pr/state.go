// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/github"

	"go-github-cli/internal/cli/cliutil"
	"go-github-cli/internal/config"
)

// newCloseCmd registers `pr close`. There is no `pr reopen` — pkg/github's
// pr.go only wraps Close, not Reopen (see docs/design.md).
func newCloseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "close <number>",
		Short: "Pull Request를 닫는다 (병합 없이)",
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

			client, err := api.NewClient(cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			closed, err := api.ClosePullRequest(cmd.Context(), client, owner, name, number)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newPRResult(closed, owner+"/"+name, cfg.Output.DateFormat), nil)
		},
	}
}
