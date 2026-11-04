// @author Seok Kyun. Choi.
// @since 2026-07-04
package tag

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newUpdateCmd returns a stub `tag update` command that always rejects
// before making any network call. Dooray's REST API has no endpoint to
// rename or recolor an existing tag — the only mutable field is a tag
// group's mandatory/selectOne attribute (see `tag group update`).
func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <tag-id>",
		Short: "지원하지 않음 — Dooray API에 태그 이름·색상 수정 기능이 없다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("Dooray REST API는 태그 이름·색상 수정을 지원하지 않습니다 — 태그 그룹의 mandatory/selectOne만 `tag group update`로 변경할 수 있습니다")
		},
	}

	return cmd
}
