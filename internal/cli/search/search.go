// @author Seok Kyun. Choi.
// @since 2026-07-26
package search

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab"
)

// NewCommand returns the `search` command with its issues/mrs/commits/
// projects subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "이슈/MR/커밋/프로젝트를 검색한다 (--project/--group 생략 시 전역 검색)",
	}

	cmd.AddCommand(newIssuesCmd(), newMRsCmd(), newCommitsCmd(), newProjectsCmd())

	return cmd
}

func addScopeFlags(cmd *cobra.Command) {
	cmd.Flags().String("group", "", "그룹 범위로 검색 (--project 생략 시 사용)")
}

// scopedInput builds a SearchInput from the shared --project (root
// persistent flag)/--group flags plus query.
func scopedInput(flags *pflag.FlagSet, query string) api.SearchInput {
	project, _ := flags.GetString("project")
	group, _ := flags.GetString("group")
	page, _ := flags.GetInt("page")
	perPage, _ := flags.GetInt("per-page")

	return api.SearchInput{
		Query:       query,
		ProjectPath: project,
		Group:       group,
		Page:        page,
		PerPage:     perPage,
	}
}

func addPageFlags(cmd *cobra.Command) {
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")
}
