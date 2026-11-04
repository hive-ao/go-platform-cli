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

// copyResult is the human/JSON/YAML view of a copy.
type copyResult struct {
	FileID       string `json:"fileId" yaml:"fileId"`
	DestDriveID  string `json:"destDriveId" yaml:"destDriveId"`
	DestFolderID string `json:"destFolderId" yaml:"destFolderId"`
}

// String renders copyResult for human-mode output.
func (r copyResult) String() string {
	return fmt.Sprintf("%s -> drive %s / folder %s", r.FileID, r.DestDriveID, r.DestFolderID)
}

func newCopyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "copy <file-id>",
		Short: "파일을 다른 폴더(또는 다른 드라이브)로 복사한다 (drive-id 불필요)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			destFolder, _ := cmd.Flags().GetString("dest-folder-id")
			if destFolder == "" {
				return fmt.Errorf("--dest-folder-id 플래그는 필수입니다")
			}
			destDrive, _ := cmd.Flags().GetString("dest-drive-id")
			fileID := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := resolveDriveID(client, fileID)
			if err != nil {
				return err
			}
			if destDrive == "" {
				destDrive = driveID
			}

			if err := client.CopyFile(driveID, fileID, destDrive, destFolder); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, copyResult{FileID: fileID, DestDriveID: destDrive, DestFolderID: destFolder}, nil)
		},
	}

	cmd.Flags().String("dest-drive-id", "", "복사 대상 드라이브 ID (생략 시 같은 드라이브)")
	cmd.Flags().String("dest-folder-id", "", "복사 대상 폴더 ID (필수)")

	return cmd
}
