// @author Seok Kyun. Choi.
// @since 2026-07-26
package search

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

type issueSearchItem struct {
	IID   int    `json:"iid" yaml:"iid"`
	Title string `json:"title" yaml:"title"`
	State string `json:"state" yaml:"state"`
	URL   string `json:"web_url" yaml:"web_url"`
}

type issueSearchResult []issueSearchItem

func newIssueSearchResult(issues []*gitlab.Issue) issueSearchResult {
	results := make(issueSearchResult, len(issues))
	for i, is := range issues {
		results[i] = issueSearchItem{IID: is.IID, Title: is.Title, State: is.State, URL: is.WebURL}
	}
	return results
}

// Header implements output.Tabler.
func (l issueSearchResult) Header() []string { return []string{"IID", "TITLE", "STATE"} }

// Rows implements output.Tabler.
func (l issueSearchResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("#%d", r.IID), r.Title, r.State}
	}
	return rows
}

func newIssuesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "issues <query>",
		Short: "이슈를 검색한다",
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

			issues, resp, err := api.SearchIssues(client, scopedInput(cmd.Flags(), args[0]))
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newIssueSearchResult(issues), meta)
		},
	}

	addScopeFlags(cmd)
	addPageFlags(cmd)
	return cmd
}
