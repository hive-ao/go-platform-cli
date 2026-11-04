// @author Seok Kyun. Choi.
// @since 2026-07-26
package search

import (
	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

type projectSearchItem struct {
	PathWithNamespace string `json:"path_with_namespace" yaml:"path_with_namespace"`
	Description       string `json:"description" yaml:"description"`
	URL               string `json:"web_url" yaml:"web_url"`
}

type projectSearchResult []projectSearchItem

func newProjectSearchResult(projects []*gitlab.Project) projectSearchResult {
	results := make(projectSearchResult, len(projects))
	for i, p := range projects {
		results[i] = projectSearchItem{PathWithNamespace: p.PathWithNamespace, Description: p.Description, URL: p.WebURL}
	}
	return results
}

// Header implements output.Tabler.
func (l projectSearchResult) Header() []string { return []string{"PATH", "DESCRIPTION"} }

// Rows implements output.Tabler.
func (l projectSearchResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.PathWithNamespace, r.Description}
	}
	return rows
}

func newProjectsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "projects <query>",
		Short: "프로젝트를 검색한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			projects, resp, err := api.SearchProjects(client, scopedInput(cmd.Flags(), args[0]))
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newProjectSearchResult(projects), meta)
		},
	}

	addScopeFlags(cmd)
	addPageFlags(cmd)
	return cmd
}
