// @author Seok Kyun. Choi.
// @since 2026-09-08
package file

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// moveResult is the human/JSON/YAML view of a move.
type moveResult struct {
	FileID       string `json:"fileId" yaml:"fileId"`
	DestFolderID string `json:"destFolderId" yaml:"destFolderId"`
}

// String renders moveResult for human-mode output.
func (r moveResult) String() string {
	return fmt.Sprintf("%s -> %s", r.FileID, r.DestFolderID)
}

func newMoveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "move <file-id>",
		Short: `파일을 다른 폴더로 이동한다 (drive-id 불필요). --dest-folder-id trash는 휴지통 이동일 뿐 영구삭제가 아니다 — 되돌리려면 원래 폴더 ID로 다시 move한다`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			destFolder, _ := cmd.Flags().GetString("dest-folder-id")
			if destFolder == "" {
				return fmt.Errorf("--dest-folder-id 플래그는 필수입니다 (휴지통 이동은 trash)")
			}
			fileID := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := resolveDriveID(client, fileID)
			if err != nil {
				return err
			}

			if err := client.MoveFile(driveID, fileID, destFolder); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, moveResult{FileID: fileID, DestFolderID: destFolder}, nil)
		},
	}

	cmd.Flags().String("dest-folder-id", "", "이동할 대상 폴더 ID (필수, 휴지통 이동은 trash)")

	return cmd
}
