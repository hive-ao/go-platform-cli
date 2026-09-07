// @author Seok Kyun. Choi.
// @since 2026-09-08
package file

import (
	"github.com/spf13/cobra"

	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray"
)

// NewCommand returns the `drive file` command with its list/get/upload/
// download/update/rename/copy/move subcommands. It is nested under `drive`
// (not a top-level `file` package) since a file ID alone is meaningless
// without knowing it belongs to a drive.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "file",
		Short: "드라이브 파일을 조회·업로드·다운로드·이동한다",
	}

	cmd.AddCommand(newListCmd(), newGetCmd(), newUploadCmd(), newDownloadCmd(), newUpdateCmd(), newRenameCmd(), newCopyCmd(), newMoveCmd())

	return cmd
}

// resolveDriveID resolves the drive ID an existing file belongs to via
// GetFileMeta, so file-id-scoped commands (get/download/update/rename/copy/
// move) need no --project or --drive-id — matching `wiki comment`'s
// pageID -> wikiID resolution via GetWikiPage.
func resolveDriveID(client *dooray.Client, fileID string) (string, error) {
	f, err := client.GetFileMeta(fileID)
	if err != nil {
		return "", err
	}
	return f.DriveID, nil
}
