// @author Seok Kyun. Choi.
// @since 2026-07-02
package discussion

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newResolveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "resolve <mr-iid> <discussion-id>",
		Short: "MR 인라인 댓글을 해결(resolve) 처리한다",
		Args:  cobra.ExactArgs(2),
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
			discussionID := args[1]
			unresolve, _ := cmd.Flags().GetBool("unresolve")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			if err := api.ResolveDiscussion(client, project, iid, discussionID, !unresolve); err != nil {
				return err
			}

			action := "해결됨"
			if unresolve {
				action = "해결 취소됨"
			}
			msg := fmt.Sprintf("discussion %s가 %s으로 처리되었습니다.", discussionID, action)
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, deleteResult{Message: msg}, nil)
		},
	}

	cmd.Flags().Bool("unresolve", false, "해결 상태를 취소한다")

	return cmd
}
