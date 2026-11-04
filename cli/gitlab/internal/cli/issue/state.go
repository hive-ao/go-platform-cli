// @author Seok Kyun. Choi.
// @since 2026-07-11
package issue

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newCloseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "close <iid>",
		Short: "이슈를 닫는다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			iid, err := parseIID(args[0])
			if err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			closed, err := api.CloseIssue(client, project, iid)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newIssueResult(closed, cfg.Output.DateFormat), nil)
		},
	}
}

func newReopenCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reopen <iid>",
		Short: "닫힌 이슈를 다시 연다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			iid, err := parseIID(args[0])
			if err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			reopened, err := api.ReopenIssue(client, project, iid)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newIssueResult(reopened, cfg.Output.DateFormat), nil)
		},
	}
}
