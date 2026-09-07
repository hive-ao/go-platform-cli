// @author Seok Kyun. Choi.
// @since 2026-09-08
package sharedlink

import (
	"github.com/spf13/cobra"

	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray"
)

// NewCommand returns the `drive shared-link` command with its create/list/
// get/update subcommands. Delete is not provided — the SDK excludes it
// (see ../../../../CLAUDE.md).
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "shared-link",
		Short: "드라이브 파일의 공유링크를 생성·조회·수정한다",
	}

	cmd.AddCommand(newCreateCmd(), newListCmd(), newGetCmd(), newUpdateCmd())

	return cmd
}

// resolveDriveID resolves the drive ID a file belongs to via GetFileMeta, so
// `drive shared-link` commands need only a file-id — matching
// `drive file`'s same resolution (see drive/file/file.go).
func resolveDriveID(client *dooray.Client, fileID string) (string, error) {
	f, err := client.GetFileMeta(fileID)
	if err != nil {
		return "", err
	}
	return f.DriveID, nil
}
