// @author Seok Kyun. Choi.
// @since 2026-07-12
package repo

import (
	"fmt"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// NewCommand returns the `repo` command with its list/view/create/delete
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repo",
		Short: "GitHub 저장소를 조회·생성한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newDeleteCmd())

	return cmd
}

// repoResult is the human/JSON/YAML view of a single repository.
type repoResult struct {
	Name          string `json:"name" yaml:"name"`
	FullName      string `json:"full_name" yaml:"full_name"`
	URL           string `json:"url" yaml:"url"`
	Visibility    string `json:"visibility" yaml:"visibility"`
	DefaultBranch string `json:"default_branch" yaml:"default_branch"`
}

// String renders repoResult for human-mode output (used via fmt's %v).
func (r repoResult) String() string {
	return fmt.Sprintf(
		"Name:           %s\nFull Name:      %s\nURL:            %s\nVisibility:     %s\nDefault Branch: %s",
		r.Name, r.FullName, r.URL, r.Visibility, r.DefaultBranch,
	)
}

func newRepoResult(r *github.Repository) repoResult {
	return repoResult{
		Name:          r.GetName(),
		FullName:      r.GetFullName(),
		URL:           r.GetHTMLURL(),
		Visibility:    visibilityOf(r),
		DefaultBranch: r.GetDefaultBranch(),
	}
}

func visibilityOf(r *github.Repository) string {
	if r.GetPrivate() {
		return "private"
	}
	return "public"
}

// repoListResult is the human/JSON/YAML view of a repository list; it
// implements output.Tabler for human-mode table rendering.
type repoListResult []repoResult

func newRepoListResult(repos []*github.Repository) repoListResult {
	results := make(repoListResult, len(repos))
	for i, r := range repos {
		results[i] = newRepoResult(r)
	}
	return results
}

// Header implements output.Tabler.
func (l repoListResult) Header() []string {
	return []string{"NAME", "FULL_NAME", "VISIBILITY", "URL"}
}

// Rows implements output.Tabler.
func (l repoListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, r.FullName, r.Visibility, r.URL}
	}
	return rows
}
