// @author Seok Kyun. Choi.
// @since 2026-07-04
package member

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// listItem is the human/JSON/YAML view of one member in `member list`.
type listItem struct {
	ID       string `json:"id" yaml:"id"`
	Name     string `json:"name" yaml:"name"`
	UserCode string `json:"userCode,omitempty" yaml:"userCode,omitempty"`
	Email    string `json:"email,omitempty" yaml:"email,omitempty"`
	Role     string `json:"role,omitempty" yaml:"role,omitempty"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "NAME", "USER_CODE", "EMAIL", "ROLE"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.Name, r.UserCode, r.Email, r.Role}
	}
	return rows
}

func newItem(m dooray.AdminMember) listItem {
	return listItem{ID: m.ID, Name: m.Name, UserCode: m.UserCode, Email: m.ExternalEmailAddress, Role: m.TenantMemberRole}
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "조직 전체 회원 목록을 조회한다 (Admin API 토큰 필요)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			admin, err := cliutil.RequireAdminClient(cfg)
			if err != nil {
				return err
			}

			email, _ := cmd.Flags().GetString("email")
			userCode, _ := cmd.Flags().GetString("user-code")
			role, _ := cmd.Flags().GetString("tenant-role")

			members, total, err := admin.ListMembers(dooray.ListMembersOptions{
				ExternalEmailAddress: email,
				UserCode:             userCode,
				TenantMemberRole:     role,
			})
			if err != nil {
				return err
			}

			result := make(listResult, len(members))
			for i, m := range members {
				result[i] = newItem(m)
			}

			meta := &cliutil.Meta{Total: total}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, meta)
		},
	}

	cmd.Flags().String("email", "", "외부 이메일 주소로 필터")
	cmd.Flags().String("user-code", "", "사용자 ID로 필터 (부분 일치)")
	cmd.Flags().String("tenant-role", "", "owner | admin | member | guest | leaver (기본: leaver 제외)")

	return cmd
}
