// @author Seok Kyun. Choi.
// @since 2026-09-08
package sharedlink

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// createResult is the human/JSON/YAML view of a created shared link.
type createResult struct {
	ID string `json:"id" yaml:"id"`
}

// String renders createResult for human-mode output.
func (r createResult) String() string {
	return r.ID
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <file-id>",
		Short: "파일 공유링크를 생성한다 (프로젝트 관리자 또는 파일 생성자만 가능, --expires-at 필수)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			scope, _ := cmd.Flags().GetString("scope")
			if scope == "" {
				scope = "member"
			}
			expiresAt, _ := cmd.Flags().GetString("expires-at")
			if expiresAt == "" {
				return fmt.Errorf("--expires-at 플래그는 필수입니다 (RFC3339, 예: 2026-12-31T23:59:59+09:00)")
			}
			fileID := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := resolveDriveID(client, fileID)
			if err != nil {
				return err
			}

			id, err := client.CreateSharedLink(driveID, fileID, dooray.CreateSharedLinkInput{Scope: scope, ExpiredAt: expiresAt})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, createResult{ID: id}, nil)
		},
	}

	cmd.Flags().String("scope", "member", "공유 범위 (member | memberAndGuest | memberAndGuestAndExternal)")
	cmd.Flags().String("expires-at", "", "만료 시각 (RFC3339, 필수)")

	return cmd
}
