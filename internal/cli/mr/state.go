// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"go-gitlab-cli/internal/api"
	"go-gitlab-cli/internal/cli/cliutil"
	"go-gitlab-cli/internal/config"
	"go-gitlab-cli/internal/output"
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
			if !yes {
				ok, err := confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("MR !%d를 닫으시겠습니까?", iid))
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

			return output.Write(cmd.OutOrStdout(), output.Format(cfg.Output.Format), newMRResult(closed, cfg.Output.DateFormat))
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
			if !yes {
				ok, err := confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("MR !%d를 영구 삭제하시겠습니까? 되돌릴 수 없습니다.", iid))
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

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "MR !%d를 삭제했습니다.\n", iid)
			return err
		},
	}

	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}

// confirm prompts the user with a y/N question and reports whether they
// confirmed.
func confirm(in io.Reader, out io.Writer, prompt string) (bool, error) {
	if _, err := fmt.Fprintf(out, "%s [y/N] ", prompt); err != nil {
		return false, err
	}

	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}

	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}
