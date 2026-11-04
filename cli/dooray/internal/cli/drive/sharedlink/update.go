// @author Seok Kyun. Choi.
// @since 2026-09-08
package sharedlink

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// updateResult is the human/JSON/YAML view of a shared-link update.
type updateResult struct {
	ID string `json:"id" yaml:"id"`
}

// String renders updateResult for human-mode output.
func (r updateResult) String() string {
	return r.ID
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <file-id> <link-id>",
		Short: "공유링크의 범위·만료 시각을 수정한다 (부분 수정 불가 — --scope/--expires-at 둘 다 필요)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			scope, _ := cmd.Flags().GetString("scope")
			expiresAt, _ := cmd.Flags().GetString("expires-at")
			if scope == "" || expiresAt == "" {
				return fmt.Errorf("--scope와 --expires-at 플래그를 모두 지정해야 합니다 (Dooray API는 부분 수정을 지원하지 않음)")
			}
			fileID, linkID := args[0], args[1]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := resolveDriveID(client, fileID)
			if err != nil {
				return err
			}

			if err := client.UpdateSharedLink(driveID, fileID, linkID, dooray.UpdateSharedLinkInput{Scope: scope, ExpiredAt: expiresAt}); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, updateResult{ID: linkID}, nil)
		},
	}

	cmd.Flags().String("scope", "", "공유 범위 (member | memberAndGuest | memberAndGuestAndExternal)")
	cmd.Flags().String("expires-at", "", "만료 시각 (RFC3339)")

	return cmd
}
