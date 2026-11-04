// @author Seok Kyun. Choi.
// @since 2026-09-08
package file

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// listItem is the human/JSON/YAML view of one file/folder in `drive file list`.
type listItem struct {
	ID       string `json:"id" yaml:"id"`
	Name     string `json:"name" yaml:"name"`
	Type     string `json:"type" yaml:"type"`
	SubType  string `json:"subType,omitempty" yaml:"subType,omitempty"`
	MimeType string `json:"mimeType,omitempty" yaml:"mimeType,omitempty"`
	Size     int64  `json:"size,omitempty" yaml:"size,omitempty"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "NAME", "TYPE", "SUB_TYPE", "SIZE"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		size := ""
		if r.Size > 0 {
			size = strconv.FormatInt(r.Size, 10)
		}
		rows[i] = []string{r.ID, r.Name, r.Type, r.SubType, size}
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "드라이브 내 파일/폴더 목록을 조회한다 (--parent 생략 시 드라이브 루트)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			typ, _ := cmd.Flags().GetString("type")
			subTypes, _ := cmd.Flags().GetStringSlice("sub-type")
			parent, _ := cmd.Flags().GetString("parent")
			page, _ := cmd.Flags().GetInt("page")
			size, _ := cmd.Flags().GetInt("size")

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := cliutil.ResolveDriveID(cmd.Flags(), cfg, client)
			if err != nil {
				return err
			}

			files, total, err := client.ListDriveFiles(driveID, dooray.ListDriveFilesOptions{
				Type: typ, SubTypes: subTypes, ParentID: parent, Page: page, Size: size,
			})
			if err != nil {
				return err
			}

			result := make(listResult, len(files))
			for i, f := range files {
				fileSize := int64(0)
				if f.Size != nil {
					fileSize = *f.Size
				}
				result[i] = listItem{ID: f.ID, Name: f.Name, Type: f.Type, SubType: f.SubType, MimeType: f.MimeType, Size: fileSize}
			}

			meta := &cliutil.Meta{Total: total, Page: page, PerPage: size}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, meta)
		},
	}

	cmd.Flags().String("drive-id", "", "드라이브 ID (생략 시 --project로 조회)")
	cmd.Flags().String("type", "", "folder만 나열하려면 folder로 지정")
	cmd.Flags().StringSlice("sub-type", nil, "하위 타입 필터 (예: root,trash), 반복 지정 가능")
	cmd.Flags().String("parent", "", "상위 폴더 ID (생략 시 드라이브 루트)")
	cmd.Flags().Int("page", 0, "페이지 번호 (0-base)")
	cmd.Flags().Int("size", 20, "페이지 크기")

	return cmd
}
