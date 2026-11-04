// @author Seok Kyun. Choi.
// @since 2026-07-04
package group

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <group>",
		Short: "GitLab 그룹 설정을 수정한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			in := api.UpdateGroupInput{
				Name:        cliutil.OptionalString(flags, "name"),
				Path:        cliutil.OptionalString(flags, "path"),
				Visibility:  cliutil.OptionalString(flags, "visibility"),
				Description: cliutil.OptionalString(flags, "description"),
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			updated, err := api.UpdateGroup(client, args[0], in)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newGroupResult(updated), nil)
		},
	}

	cmd.Flags().String("name", "", "그룹명 변경")
	cmd.Flags().String("path", "", "그룹 경로 슬러그 변경")
	cmd.Flags().String("visibility", "", "private | internal | public")
	cmd.Flags().String("description", "", "그룹 설명 변경")

	return cmd
}
