// @author Seok Kyun. Choi.
// @since 2026-09-08
package drive

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// changeItem is the human/JSON/YAML view of one entry in `drive changes`.
type changeItem struct {
	Revision   string `json:"revision" yaml:"revision"`
	ChangeType string `json:"changeType" yaml:"changeType"`
	FileID     string `json:"fileId" yaml:"fileId"`
	FileType   string `json:"fileType,omitempty" yaml:"fileType,omitempty"`
	Name       string `json:"name,omitempty" yaml:"name,omitempty"`
	Path       string `json:"path,omitempty" yaml:"path,omitempty"`
}

// changesResult implements output.Tabler for human-mode table rendering.
type changesResult []changeItem

// Header implements output.Tabler.
func (l changesResult) Header() []string {
	return []string{"REVISION", "CHANGE_TYPE", "FILE_ID", "NAME", "PATH"}
}

// Rows implements output.Tabler.
func (l changesResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Revision, r.ChangeType, r.FileID, r.Name, r.Path}
	}
	return rows
}

func newChangesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "changes <drive-id>",
		Short: "드라이브 내 파일 변경사항을 커서 기반으로 조회한다 (--project 불필요, 폴링용)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			since, _ := cmd.Flags().GetString("since")
			fileID, _ := cmd.Flags().GetString("file-id")
			size, _ := cmd.Flags().GetInt("size")

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			changes, err := client.GetDriveChanges(args[0], dooray.DriveChangesOptions{LatestRevision: since, FileID: fileID, Size: size})
			if err != nil {
				return err
			}

			result := make(changesResult, len(changes))
			for i, c := range changes {
				result[i] = changeItem{
					Revision: c.Revision, ChangeType: c.ChangeType,
					FileID: c.File.ID, FileType: c.File.Type, Name: c.File.Name, Path: c.File.Path,
				}
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("since", "", "조회할 변경사항 기준점(revision), 생략 시 0")
	cmd.Flags().String("file-id", "", "같은 revision에 여러 파일이 걸릴 때 이어서 조회할 기준 file-id")
	cmd.Flags().Int("size", 20, "조회할 개수 (기본 20, 최대 200)")

	return cmd
}
