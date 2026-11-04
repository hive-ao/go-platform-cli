// @author Seok Kyun. Choi.
// @since 2026-07-04
package member

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// getResult is the human/JSON/YAML view of a single member's detail.
type getResult listItem

// String renders getResult for human-mode output.
func (r getResult) String() string {
	return fmt.Sprintf("ID:       %s\nName:     %s\nUserCode: %s\nEmail:    %s\nRole:     %s", r.ID, r.Name, r.UserCode, r.Email, r.Role)
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <member-id>",
		Short: "회원 상세 정보를 조회한다 (Admin API 토큰 필요)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			admin, err := cliutil.RequireAdminClient(cfg)
			if err != nil {
				return err
			}

			m, err := admin.GetMember(args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, getResult(newItem(*m)), nil)
		},
	}

	return cmd
}
