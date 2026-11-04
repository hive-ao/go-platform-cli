// @author Seok Kyun. Choi.
// @since 2026-07-02
package comment

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <mr-iid>",
		Short: "MR 댓글 목록을 조회한다",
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
			iid, err := parseInt("MR IID", args[0])
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")
			includeSystem, _ := flags.GetBool("system")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			notes, resp, err := api.ListComments(client, api.ListCommentsInput{
				ProjectPath:     project,
				MergeRequestIID: iid,
				IncludeSystem:   includeSystem,
				Page:            page,
				PerPage:         perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCommentListResult(notes, cfg.Output.DateFormat), meta)
		},
	}

	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 50, "페이지당 항목 수")
	cmd.Flags().Bool("system", false, "시스템 노트 포함 여부")

	return cmd
}
