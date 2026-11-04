// @author Seok Kyun. Choi.
// @since 2026-07-26
package member

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

func newProjectListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "project-list",
		Short: "업무 담당자로 지정할 수 있는 프로젝트 멤버를 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}
			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}
			members, err := client.FetchMembers(info.ID)
			if err != nil {
				return err
			}
			result := make(listResult, len(members))
			for i, item := range members {
				result[i] = listItem{
					ID: item.OrganizationMemberID, Name: item.Name, UserCode: item.UserCode, Email: item.Email,
				}
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, &cliutil.Meta{Total: len(result)})
		},
	}
}
