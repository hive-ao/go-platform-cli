// @author Seok Kyun. Choi.
// @since 2026-09-08
package file

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// uploadResult is the human/JSON/YAML view of an uploaded file.
type uploadResult struct {
	ID      string `json:"id" yaml:"id"`
	DriveID string `json:"driveId" yaml:"driveId"`
	Name    string `json:"name" yaml:"name"`
	Version int    `json:"version" yaml:"version"`
}

// String renders uploadResult for human-mode output.
func (r uploadResult) String() string {
	return r.ID
}

func newUploadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "upload <local-file>",
		Short: "로컬 파일을 드라이브에 1건 업로드한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			parent, _ := cmd.Flags().GetString("parent")
			localPath := args[0]

			f, err := os.Open(localPath)
			if err != nil {
				return err
			}
			defer f.Close()

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := cliutil.ResolveDriveID(cmd.Flags(), cfg, client)
			if err != nil {
				return err
			}
			if cfg.Dooray.FileHost != "" {
				client.SetFileHost(cfg.Dooray.FileHost)
			}

			uploaded, err := client.UploadFile(driveID, parent, filepath.Base(localPath), f)
			if err != nil {
				return err
			}

			result := uploadResult{ID: uploaded.ID, DriveID: uploaded.DriveID, Name: uploaded.Name, Version: uploaded.Version}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("drive-id", "", "드라이브 ID (생략 시 --project로 조회)")
	cmd.Flags().String("parent", "", "업로드할 상위 폴더 ID (생략 시 드라이브 루트)")

	return cmd
}
