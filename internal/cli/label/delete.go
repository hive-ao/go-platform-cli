// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newDeleteCmd registers `label delete` for discoverability but always
// refuses to run it — mirrors `project delete`/`group delete` (see
// docs/design.md). The SDK deliberately doesn't wrap DeleteLabel/
// DeleteGroupLabel either, so this never touches the GitLab API.
func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <name>",
		Short: "라벨을 삭제한다 (지원하지 않음 — 항상 거부)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf(
				"label delete는 지원하지 않습니다: 라벨을 삭제하면 그 라벨이 붙어 있던 모든 이슈·MR에서 연결이 되돌릴 수 없이 사라지는 작업이라 이 CLI에서 의도적으로 막아뒀습니다. GitLab 웹 UI에서 %s 라벨을 직접 삭제하세요",
				args[0],
			)
		},
	}
}
