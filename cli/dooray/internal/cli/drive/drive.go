// @author Seok Kyun. Choi.
// @since 2026-09-08
package drive

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/drive/file"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/drive/folder"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/drive/sharedlink"
)

// NewCommand returns the `drive` command with its list/get/changes/file/
// folder/shared-link subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "drive",
		Short: "두레이 드라이브(파일 저장소)를 조회·관리한다",
	}

	cmd.AddCommand(newListCmd(), newGetCmd(), newChangesCmd(), file.NewCommand(), folder.NewCommand(), sharedlink.NewCommand())

	return cmd
}
