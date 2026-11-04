// @author Seok Kyun. Choi.
// @since 2026-07-26
package release

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <tag>",
		Short: "릴리스를 생성한다. tag가 존재하지 않으면 --ref 기준으로 자동 생성된다",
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
			name, _ := flags.GetString("name")
			description, _ := flags.GetString("description")
			ref, _ := flags.GetString("ref")

			created, err := api.CreateRelease(client, api.CreateReleaseInput{
				ProjectPath: project,
				TagName:     args[0],
				Name:        name,
				Description: description,
				Ref:         ref,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newReleaseViewResult(created), nil)
		},
	}

	cmd.Flags().StringP("name", "n", "", "릴리스 이름 (기본값: tag와 동일)")
	cmd.Flags().StringP("description", "d", "", "릴리스 설명")
	cmd.Flags().String("ref", "", "tag가 없을 때 태그를 생성할 기준 브랜치/SHA (기본값: 기본 브랜치)")

	return cmd
}
