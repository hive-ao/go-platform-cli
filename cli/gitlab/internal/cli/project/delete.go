// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newDeleteCmd registers `project delete` for discoverability but always
// refuses to run it — see docs/design.md for why.
func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <group/project>",
		Short: "GitLab 프로젝트를 삭제한다 (지원하지 않음 — 항상 거부)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf(
				"project delete는 지원하지 않습니다: 저장소·이슈·위키·CI 설정이 전부 사라지는 되돌릴 수 없는 작업이라 이 CLI에서 의도적으로 막아뒀습니다. GitLab 웹 UI에서 %s의 Settings > General > Advanced > Delete project로 직접 삭제하세요",
				args[0],
			)
		},
	}
}
