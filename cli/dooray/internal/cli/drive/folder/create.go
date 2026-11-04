// @author Seok Kyun. Choi.
// @since 2026-09-08
package folder

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// createResult is the human/JSON/YAML view of a created folder.
type createResult struct {
	ID   string `json:"id" yaml:"id"`
	Name string `json:"name" yaml:"name"`
}

// String renders createResult for human-mode output.
func (r createResult) String() string {
	return r.ID
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <parent-folder-id>",
		Short: "폴더를 생성한다 (드라이브 루트 폴더 ID는 `drive file list`의 subType=root 항목에서 확인)",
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
			parentFolderID := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := cliutil.ResolveDriveID(cmd.Flags(), cfg, client)
			if err != nil {
				return err
			}

			id, err := client.CreateFolder(driveID, parentFolderID, name)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, createResult{ID: id, Name: name}, nil)
		},
	}

	cmd.Flags().String("drive-id", "", "드라이브 ID (생략 시 --project로 조회)")
	cmd.Flags().String("name", "", "폴더 이름 (필수)")

	return cmd
}
