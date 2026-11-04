// @author Seok Kyun. Choi.
// @since 2026-07-04
package group

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "GitLab 그룹을 생성한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			path, _ := flags.GetString("path")
			if path == "" {
				path = args[0]
			}
			visibility, _ := flags.GetString("visibility")
			description, _ := flags.GetString("description")
			parent, _ := flags.GetString("parent")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			created, err := api.CreateGroup(client, api.CreateGroupInput{
				Name:        args[0],
				Path:        path,
				Visibility:  visibility,
				Description: description,
				ParentGroup: parent,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newGroupResult(created), nil)
		},
	}

	cmd.Flags().String("path", "", "그룹 경로 슬러그 (생략 시 name과 동일)")
	cmd.Flags().String("visibility", "private", "private | internal | public")
	cmd.Flags().String("description", "", "그룹 설명")
	cmd.Flags().String("parent", "", "상위 그룹 경로 (지정하면 하위 그룹으로 생성)")

	return cmd
}
