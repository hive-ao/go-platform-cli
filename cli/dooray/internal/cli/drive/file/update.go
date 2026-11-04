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

// updateResult is the human/JSON/YAML view of a file's new version.
type updateResult struct {
	ID      string `json:"id" yaml:"id"`
	Version int    `json:"version" yaml:"version"`
}

// String renders updateResult for human-mode output.
func (r updateResult) String() string {
	return r.ID
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <file-id> <local-file>",
		Short: "기존 파일에 새 버전을 업로드한다 (drive-id 불필요)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			fileID := args[0]
			localPath := args[1]

			f, err := os.Open(localPath)
			if err != nil {
				return err
			}
			defer f.Close()

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := resolveDriveID(client, fileID)
			if err != nil {
				return err
			}
			if cfg.Dooray.FileHost != "" {
				client.SetFileHost(cfg.Dooray.FileHost)
			}

			v, err := client.UpdateFileContent(driveID, fileID, filepath.Base(localPath), f)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, updateResult{ID: v.ID, Version: v.Version}, nil)
		},
	}

	return cmd
}
