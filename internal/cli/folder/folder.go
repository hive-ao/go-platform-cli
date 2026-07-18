// @author Seok Kyun. Choi.
// @since 2026-07-19
package folder

import (
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana"
)

// NewCommand returns the `folder` command with its list/view subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "folder",
		Short: "Grafana 대시보드 폴더를 조회한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd())

	return cmd
}

// folderResult is the human/JSON/YAML view of a single folder.
type folderResult struct {
	UID       string `json:"uid" yaml:"uid"`
	Title     string `json:"title" yaml:"title"`
	URL       string `json:"url" yaml:"url"`
	ParentUID string `json:"parent_uid,omitempty" yaml:"parent_uid,omitempty"`
}

// String renders folderResult for human-mode output (used via fmt's %v).
func (r folderResult) String() string {
	return fmt.Sprintf("UID:        %s\nTitle:      %s\nURL:        %s\nParent UID: %s", r.UID, r.Title, r.URL, r.ParentUID)
}

func newFolderResult(f *grafana.Folder) folderResult {
	return folderResult{UID: f.UID, Title: f.Title, URL: f.URL, ParentUID: f.ParentUID}
}

// folderListResult is the human/JSON/YAML view of a folder list; it
// implements output.Tabler for human-mode table rendering.
type folderListResult []folderResult

func newFolderListResult(folders []grafana.Folder) folderListResult {
	results := make(folderListResult, len(folders))
	for i, f := range folders {
		results[i] = newFolderResult(&f)
	}
	return results
}

// Header implements output.Tabler.
func (l folderListResult) Header() []string {
	return []string{"UID", "TITLE", "PARENT UID"}
}

// Rows implements output.Tabler.
func (l folderListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.UID, r.Title, r.ParentUID}
	}
	return rows
}
