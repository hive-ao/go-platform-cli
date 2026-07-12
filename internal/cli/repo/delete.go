// @author Seok Kyun. Choi.
// @since 2026-07-12
package repo

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newDeleteCmd registers `repo delete` for discoverability but always
// refuses to run it — see docs/design.md for why.
func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <owner/repo>",
		Short: "GitHub 저장소를 삭제한다 (지원하지 않음 — 항상 거부)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf(
				"repo delete는 지원하지 않습니다: 저장소·이슈·PR·Actions·Release가 전부 사라지는 되돌릴 수 없는 작업이라 이 CLI에서 의도적으로 막아뒀습니다. GitHub 웹 UI에서 %s의 Settings > Danger Zone > Delete this repository로 직접 삭제하세요",
				args[0],
			)
		},
	}
}
