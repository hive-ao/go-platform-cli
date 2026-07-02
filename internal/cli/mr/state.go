// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"fmt"

	"github.com/spf13/cobra"

	"go-gitlab-cli/internal/api"
	"go-gitlab-cli/internal/cli/cliutil"
	"go-gitlab-cli/internal/config"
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

func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <iid>",
		Short: "MR을 영구 삭제한다 (되돌릴 수 없음)",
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
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("MR !%d를 영구 삭제하시겠습니까? 되돌릴 수 없습니다.", iid))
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

			if err := api.DeleteMergeRequest(client, project, iid); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, deleteResult{Message: fmt.Sprintf("MR !%d를 삭제했습니다.", iid)}, nil)
		},
	}

	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}
