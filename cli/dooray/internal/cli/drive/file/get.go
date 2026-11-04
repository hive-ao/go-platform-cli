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

// getResult is the human/JSON/YAML view of a single file's detail.
type getResult struct {
	ID        string `json:"id" yaml:"id"`
	DriveID   string `json:"driveId" yaml:"driveId"`
	Name      string `json:"name" yaml:"name"`
	Type      string `json:"type" yaml:"type"`
	SubType   string `json:"subType,omitempty" yaml:"subType,omitempty"`
	MimeType  string `json:"mimeType,omitempty" yaml:"mimeType,omitempty"`
	Size      int64  `json:"size,omitempty" yaml:"size,omitempty"`
	Version   int    `json:"version" yaml:"version"`
	CreatedAt string `json:"createdAt,omitempty" yaml:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty" yaml:"updatedAt,omitempty"`
}

// String renders getResult for human-mode output.
func (r getResult) String() string {
	return fmt.Sprintf("ID:       %s\nDriveID:  %s\nName:     %s\nType:     %s/%s\nVersion:  %d\nSize:     %d",
		r.ID, r.DriveID, r.Name, r.Type, r.SubType, r.Version, r.Size)
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <file-id>",
		Short: "파일 메타 정보를 조회한다 (drive-id 불필요, file-id만으로 조회)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			f, err := client.GetFileMeta(args[0])
			if err != nil {
				return err
			}

			size := int64(0)
			if f.Size != nil {
				size = *f.Size
			}
			result := getResult{
				ID: f.ID, DriveID: f.DriveID, Name: f.Name, Type: f.Type, SubType: f.SubType,
				MimeType: f.MimeType, Size: size, Version: f.Version,
				CreatedAt: f.CreatedAt, UpdatedAt: f.UpdatedAt,
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
