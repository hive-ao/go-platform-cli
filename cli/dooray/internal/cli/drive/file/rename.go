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

// renameResult is the human/JSON/YAML view of a rename.
type renameResult struct {
	ID   string `json:"id" yaml:"id"`
	Name string `json:"name" yaml:"name"`
}

// String renders renameResult for human-mode output.
func (r renameResult) String() string {
	return r.ID
}

func newRenameCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rename <file-id>",
		Short: "파일/폴더 이름을 변경한다 (drive-id 불필요, Dooray가 허용하는 유일한 메타 수정)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			name, _ := cmd.Flags().GetString("name")
			if name == "" {
				return fmt.Errorf("--name 플래그는 필수입니다")
			}
			fileID := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := resolveDriveID(client, fileID)
			if err != nil {
				return err
			}

			if err := client.RenameFile(driveID, fileID, name); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, renameResult{ID: fileID, Name: name}, nil)
		},
	}

	cmd.Flags().String("name", "", "새 이름 (필수)")

	return cmd
}
