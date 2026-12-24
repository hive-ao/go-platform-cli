// @author Seok Kyun. Choi.
// @since 2026-07-04
package group

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"
)

// NewCommand returns the `group` command with its list/create/update/
// delete/variable subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group",
		Short: "GitLab 그룹을 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newCreateCmd(), newUpdateCmd(), newDeleteCmd(), newVariableCmd())

	return cmd
}

// groupResult is the human/JSON/YAML view of a single group.
type groupResult struct {
	Name        string `json:"name" yaml:"name"`
	Path        string `json:"path" yaml:"path"`
	FullPath    string `json:"full_path" yaml:"full_path"`
	Visibility  string `json:"visibility" yaml:"visibility"`
	Description string `json:"description" yaml:"description"`
	URL         string `json:"url" yaml:"url"`
}

// String renders groupResult for human-mode output (used via fmt's %v).
func (r groupResult) String() string {
	return fmt.Sprintf(
		"Name:        %s\nPath:        %s\nVisibility:  %s\nDescription: %s\nURL:         %s",
		r.Name, r.FullPath, r.Visibility, r.Description, r.URL,
	)
}

func newGroupResult(g *gitlab.Group) groupResult {
	return groupResult{
		Name:        g.Name,
		Path:        g.Path,
		FullPath:    g.FullPath,
		Visibility:  string(g.Visibility),
		Description: g.Description,
		URL:         g.WebURL,
	}
}

// groupListResult is the human/JSON/YAML view of a group list; it
// implements output.Tabler for human-mode table rendering.
type groupListResult []groupResult

func newGroupListResult(groups []*gitlab.Group) groupListResult {
	results := make(groupListResult, len(groups))
	for i, g := range groups {
		results[i] = newGroupResult(g)
	}
	return results
}

// Header implements output.Tabler.
func (l groupListResult) Header() []string {
	return []string{"NAME", "PATH", "VISIBILITY", "URL"}
}

// Rows implements output.Tabler.
func (l groupListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, r.FullPath, r.Visibility, r.URL}
	}
	return rows
}
