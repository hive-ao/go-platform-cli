// @author Seok Kyun. Choi.
// @since 2026-07-04
package wiki

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// listItem is the human/JSON/YAML view of one page in `wiki list`.
type listItem struct {
	ID           string `json:"id" yaml:"id"`
	Subject      string `json:"subject" yaml:"subject"`
	ParentPageID string `json:"parentPageId,omitempty" yaml:"parentPageId,omitempty"`
	Root         bool   `json:"root" yaml:"root"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "SUBJECT", "ROOT"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		root := "false"
		if r.Root {
			root = "true"
		}
		rows[i] = []string{r.ID, r.Subject, root}
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "위키 페이지 목록을 조회한다 (같은 depth의 sibling 페이지들)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}
			parent, _ := cmd.Flags().GetString("parent")

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}
			if info.WikiID == "" {
				return fmt.Errorf("프로젝트 %q에 위키가 없습니다", project)
			}

			pages, err := client.ListWikiPages(info.WikiID, parent)
			if err != nil {
				return err
			}

			result := make(listResult, len(pages))
			for i, p := range pages {
				result[i] = listItem{ID: p.ID, Subject: p.Subject, ParentPageID: p.ParentPageID, Root: p.Root}
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("parent", "", "상위 페이지 ID (생략 시 최상위 페이지 목록)")

	return cmd
}
