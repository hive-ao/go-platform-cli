// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newCloseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "close <iid>",
		Short: "MR을 닫는다 (삭제 아님)",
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

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("MR !%d를 닫으시겠습니까?", iid))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			closed, err := api.CloseMergeRequest(client, project, iid)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMRResult(closed, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}

func newReopenCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reopen <iid>",
		Short: "닫힌 MR을 다시 연다",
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

			reopened, err := api.ReopenMergeRequest(client, project, iid)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMRResult(reopened, cfg.Output.DateFormat), nil)
		},
	}
}

// newDeleteCmd registers `mr delete` for discoverability but always
// refuses to run it — mirrors `project delete`/`group delete` (see
// docs/design.md). Guides the user to `mr close` instead.
func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <iid>",
		Short: "MR을 삭제한다 (지원하지 않음 — 항상 거부, mr close를 사용하세요)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf(
				"mr delete는 지원하지 않습니다: MR 삭제는 되돌릴 수 없는 작업이라 이 CLI에서 의도적으로 막아뒀습니다. 대부분의 경우 'gitlab-cli mr close --project <project> %s'로 MR을 닫는 것으로 충분합니다 — 닫은 MR은 언제든 다시 열 수 있습니다. 정말 삭제가 필요하면 GitLab 웹 UI에서 직접 삭제하세요",
				args[0],
			)
		},
	}
}
