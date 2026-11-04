// @author Seok Kyun. Choi.
// @since 2026-07-26
package post

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

func newChildrenCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "children <number|id>",
		Short: "업무의 하위 업무 목록을 조회한다",
		Args:  cobra.ExactArgs(1),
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
			parentID, _, err := dooray.ResolvePost(client, info.ID, project, args[0])
			if err != nil {
				return err
			}
			page, _ := cmd.Flags().GetInt("page")
			size, _ := cmd.Flags().GetInt("size")
			posts, total, err := client.ListPosts(info.ID, dooray.ListPostsOptions{
				ParentPostID: parentID, Page: page, Size: size,
			})
			if err != nil {
				return err
			}
			result := make(listResult, len(posts))
			for i, item := range posts {
				result[i] = listItem{
					Number: item.Number, TaskNumber: item.TaskNumber, Subject: item.Subject,
					Workflow: item.WorkflowName, Closed: item.Closed,
				}
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, &cliutil.Meta{Total: total, Page: page, PerPage: size})
		},
	}
	cmd.Flags().Int("page", 0, "페이지 번호 (0-base)")
	cmd.Flags().Int("size", 20, "페이지 크기 (최대 100)")
	return cmd
}
