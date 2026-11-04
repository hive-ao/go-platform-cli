// @author Seok Kyun. Choi.
// @since 2026-09-08
package file

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// downloadResult is the human/JSON/YAML view of a completed download.
type downloadResult struct {
	FileID string `json:"fileId" yaml:"fileId"`
	Output string `json:"output" yaml:"output"`
	Bytes  int64  `json:"bytes" yaml:"bytes"`
}

// String renders downloadResult for human-mode output.
func (r downloadResult) String() string {
	return fmt.Sprintf("%s (%d bytes)", r.Output, r.Bytes)
}

func newDownloadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "download <file-id>",
		Short: "파일 원본을 다운로드한다 (drive-id 불필요, --output 필수)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			output, _ := cmd.Flags().GetString("output")
			if output == "" {
				return fmt.Errorf("--output 플래그는 필수입니다 (저장할 로컬 경로)")
			}
			fileID := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := resolveDriveID(client, fileID)
			if err != nil {
				return err
			}
			if cfg.Dooray.FileHost != "" {
				client.SetFileHost(cfg.Dooray.FileHost)
			}

			rc, err := client.DownloadFile(driveID, fileID)
			if err != nil {
				return err
			}
			defer rc.Close()

			out, err := os.Create(output)
			if err != nil {
				return err
			}
			defer out.Close()

			n, err := io.Copy(out, rc)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, downloadResult{FileID: fileID, Output: output, Bytes: n}, nil)
		},
	}

	cmd.Flags().String("output", "", "저장할 로컬 파일 경로 (필수)")

	return cmd
}
