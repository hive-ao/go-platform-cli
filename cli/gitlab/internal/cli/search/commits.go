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

type commitSearchItem struct {
	ShortID string `json:"short_id" yaml:"short_id"`
	Title   string `json:"title" yaml:"title"`
	Author  string `json:"author_name" yaml:"author_name"`
}

type commitSearchResult []commitSearchItem

func newCommitSearchResult(commits []*gitlab.Commit) commitSearchResult {
	results := make(commitSearchResult, len(commits))
	for i, c := range commits {
		results[i] = commitSearchItem{ShortID: c.ShortID, Title: c.Title, Author: c.AuthorName}
	}
	return results
}

// Header implements output.Tabler.
func (l commitSearchResult) Header() []string { return []string{"SHA", "TITLE", "AUTHOR"} }

// Rows implements output.Tabler.
func (l commitSearchResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ShortID, r.Title, r.Author}
	}
	return rows
}

func newCommitsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "commits <query>",
		Short: "커밋을 검색한다 (--project 또는 --group 필수 — 전역 검색 미지원)",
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

			commits, resp, err := api.SearchCommits(client, scopedInput(cmd.Flags(), args[0]))
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCommitSearchResult(commits), meta)
		},
	}

	addScopeFlags(cmd)
	addPageFlags(cmd)
	return cmd
}
