// @author Seok Kyun. Choi.
// @since 2026-07-26
package release

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <tag>",
		Short: "릴리스를 수정한다",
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

			flags := cmd.Flags()
			in := api.UpdateReleaseInput{
				Name:        cliutil.OptionalString(flags, "name"),
				Description: cliutil.OptionalString(flags, "description"),
			}

			updated, err := api.UpdateRelease(client, project, args[0], in)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newReleaseViewResult(updated), nil)
		},
	}

	cmd.Flags().StringP("name", "n", "", "이름 변경")
	cmd.Flags().StringP("description", "d", "", "설명 변경")

	return cmd
}
