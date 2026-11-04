// @author Seok Kyun. Choi.
// @since 2026-07-04
package tag

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newDeleteCmd returns a stub `tag delete` command that always rejects
// before making any network call. Dooray's REST API has no endpoint to
// delete a tag.
func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <tag-id>",
		Short: "지원하지 않음 — Dooray API에 태그 삭제 기능이 없다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("Dooray REST API는 태그 삭제를 지원하지 않습니다")
		},
	}

	return cmd
}
