// @author Seok Kyun. Choi.
// @since 2026-07-04
package group

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newDeleteCmd registers `group delete` for discoverability but always
// refuses to run it — mirrors `project delete` (see docs/design.md).
func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <group>",
		Short: "GitLab 그룹을 삭제한다 (지원하지 않음 — 항상 거부)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf(
				"group delete는 지원하지 않습니다: 그룹에 속한 모든 프로젝트·하위 그룹이 함께 사라지는 되돌릴 수 없는 작업이라 이 CLI에서 의도적으로 막아뒀습니다. GitLab 웹 UI에서 %s의 Settings > General > Advanced > Remove group으로 직접 삭제하세요",
				args[0],
			)
		},
	}
}
