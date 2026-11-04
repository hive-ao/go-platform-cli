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

type mrSearchItem struct {
	IID   int    `json:"iid" yaml:"iid"`
	Title string `json:"title" yaml:"title"`
	State string `json:"state" yaml:"state"`
	URL   string `json:"web_url" yaml:"web_url"`
}

type mrSearchResult []mrSearchItem

func newMRSearchResult(mrs []*gitlab.MergeRequest) mrSearchResult {
	results := make(mrSearchResult, len(mrs))
	for i, mr := range mrs {
		results[i] = mrSearchItem{IID: mr.IID, Title: mr.Title, State: mr.State, URL: mr.WebURL}
	}
	return results
}

// Header implements output.Tabler.
func (l mrSearchResult) Header() []string { return []string{"IID", "TITLE", "STATE"} }

// Rows implements output.Tabler.
func (l mrSearchResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("!%d", r.IID), r.Title, r.State}
	}
	return rows
}

func newMRsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mrs <query>",
		Short: "MR을 검색한다",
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

			mrs, resp, err := api.SearchMergeRequests(client, scopedInput(cmd.Flags(), args[0]))
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMRSearchResult(mrs), meta)
		},
	}

	addScopeFlags(cmd)
	addPageFlags(cmd)
	return cmd
}
