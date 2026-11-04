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

// getResult is the human/JSON/YAML view of a single shared link's detail.
type getResult struct {
	ID         string `json:"id" yaml:"id"`
	SharedLink string `json:"sharedLink" yaml:"sharedLink"`
	Scope      string `json:"scope" yaml:"scope"`
	CreatedAt  string `json:"createdAt,omitempty" yaml:"createdAt,omitempty"`
	ExpiredAt  string `json:"expiredAt,omitempty" yaml:"expiredAt,omitempty"`
}

// String renders getResult for human-mode output.
func (r getResult) String() string {
	return fmt.Sprintf("ID: %s\nScope: %s\nExpiredAt: %s\n%s", r.ID, r.Scope, r.ExpiredAt, r.SharedLink)
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <file-id> <link-id>",
		Short: "공유링크 상세 정보를 조회한다",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			fileID, linkID := args[0], args[1]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := resolveDriveID(client, fileID)
			if err != nil {
				return err
			}

			l, err := client.GetSharedLink(driveID, fileID, linkID)
			if err != nil {
				return err
			}

			result := getResult{ID: l.ID, SharedLink: l.SharedLink, Scope: l.Scope, CreatedAt: l.CreatedAt, ExpiredAt: l.ExpiredAt}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
