// @author Seok Kyun. Choi.
// @since 2026-12-24
package group

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/civar"
)

func newVariableCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "variable",
		Short: "그룹 CI/CD 변수를 조회하고 Protected를 바꾼다 (값은 출력하지 않는다)",
	}
	cmd.AddCommand(civar.NewListCommand(civar.Group), civar.NewProtectCommand(civar.Group))
	return cmd
}
