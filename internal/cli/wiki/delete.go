// @author Seok Kyun. Choi.
// @since 2026-07-04
package wiki

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/syaku/go-dooray-cli/internal/cli/cliutil"
	"github.com/syaku/go-dooray-cli/internal/config"
	"github.com/syaku/go-dooray-cli/internal/dooray"
)

// deleteResult is the human/JSON/YAML view of a deleted wiki page.
type deleteResult struct {
	Message string `json:"message" yaml:"message"`
}

// String renders deleteResult for human-mode output.
func (r deleteResult) String() string {
	return r.Message
}

// newDeleteCmd returns `wiki delete`. This permanently deletes the wiki
// page (Dooray has no undo/trash for it), so it prompts for confirmation
// unless --yes is given or agent mode is active, matching `post comment
// delete`'s pattern.
func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <page-id>",
		Short: "위키 페이지를 삭제한다 (되돌릴 수 없음)",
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
			pageID := args[0]

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("위키 페이지 %s를 삭제하시겠습니까?", pageID))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}
			if info.WikiID == "" {
				return fmt.Errorf("프로젝트 %q에 위키가 없습니다", project)
			}

			if err := client.DeleteWikiPage(info.WikiID, pageID); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, deleteResult{Message: fmt.Sprintf("위키 페이지 %s를 삭제했습니다.", pageID)}, nil)
		},
	}

	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}
