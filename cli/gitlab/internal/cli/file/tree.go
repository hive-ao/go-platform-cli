// @author Seok Kyun. Choi.
// @since 2026-07-26
package file

import (
	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// treeItem is the human/JSON/YAML view of a single tree entry.
type treeItem struct {
	Path string `json:"path" yaml:"path"`
	Type string `json:"type" yaml:"type"` // "blob" or "tree"
}

type treeResult []treeItem

func newTreeResult(nodes []*gitlab.TreeNode) treeResult {
	results := make(treeResult, len(nodes))
	for i, n := range nodes {
		results[i] = treeItem{Path: n.Path, Type: n.Type}
	}
	return results
}

// Header implements output.Tabler.
func (l treeResult) Header() []string { return []string{"TYPE", "PATH"} }

// Rows implements output.Tabler.
func (l treeResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Type, r.Path}
	}
	return rows
}

func newTreeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tree",
		Short: "저장소 디렉토리/파일 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			path, _ := flags.GetString("path")
			ref, _ := flags.GetString("ref")
			recursive, _ := flags.GetBool("recursive")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			nodes, resp, err := api.ListRepositoryTree(client, api.ListRepositoryTreeInput{
				ProjectPath: project,
				Path:        path,
				Ref:         ref,
				Recursive:   recursive,
				Page:        page,
				PerPage:     perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTreeResult(nodes), meta)
		},
	}

	cmd.Flags().String("path", "", "하위 디렉토리 (기본값: 저장소 루트)")
	cmd.Flags().String("ref", "", "브랜치명, 태그, 또는 커밋 SHA (기본값: 프로젝트 기본 브랜치)")
	cmd.Flags().Bool("recursive", false, "하위 디렉토리 전체 재귀 조회")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}
