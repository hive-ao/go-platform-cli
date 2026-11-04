// @author Seok Kyun. Choi.
// @since 2026-07-11
package issue

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <iid>",
		Short: "이슈 상세 정보를 조회한다",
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

			i, err := api.GetIssue(client, project, iid)
			if err != nil {
				return err
			}

			result := newIssueResult(i, cfg.Output.DateFormat)
			result.Description = i.Description

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}
}
