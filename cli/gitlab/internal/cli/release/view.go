// @author Seok Kyun. Choi.
// @since 2026-07-26
package release

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
)

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <tag>",
		Short: "릴리스 상세 정보를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			r, err := api.GetRelease(client, project, args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newReleaseViewResult(r), nil)
		},
	}
}
