// @author Seok Kyun. Choi.
// @since 2026-07-03
package project

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newUpdateCmd returns a stub `project update` command that always rejects
// before making any network call. Dooray's REST API has no endpoint to
// modify an existing project (PUT /project/v1/projects/{project-id} does
// not exist — only sub-resources like workflows/tags/milestones/members
// are individually editable). The command is kept visible in --help rather
// than omitted so an agent hitting it gets an actionable explanation
// instead of a bare "unknown command" error.
func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <code>",
		Short: "지원하지 않음 — Dooray API에 프로젝트 수정 기능이 없다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("Dooray REST API는 프로젝트 수정을 지원하지 않습니다 (PUT /project/v1/projects/{id} 없음) — 코드/설명/카테고리 변경은 두레이 웹 UI에서 직접 하세요")
		},
	}

	return cmd
}
