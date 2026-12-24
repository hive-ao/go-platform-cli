// @author Seok Kyun. Choi.
// @since 2026-12-24

// Package instance holds the instance-wide (admin) commands.
package instance

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/civar"
)

// NewCommand returns the `instance` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "instance",
		Short: "인스턴스 설정을 조회·변경한다 (관리자 토큰 필요)",
	}
	variable := &cobra.Command{
		Use:   "variable",
		Short: "인스턴스 CI/CD 변수를 조회하고 Protected를 바꾼다 (값은 출력하지 않는다)",
	}
	variable.AddCommand(civar.NewListCommand(civar.Instance), civar.NewProtectCommand(civar.Instance))
	cmd.AddCommand(variable)
	return cmd
}
