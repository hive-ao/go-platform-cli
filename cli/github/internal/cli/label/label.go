// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"fmt"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// NewCommand returns the `label` command with its list/view/create/update/
// delete subcommands. GitHub labels exist at the repository level only —
// unlike go-gitlab-cli's label, there is no --project/--group scope split.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "label",
		Short: "GitHub 저장소 라벨을 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd(), newDeleteCmd())

	return cmd
}

// labelResult is the human/JSON/YAML view of a single label.
type labelResult struct {
	Name        string `json:"name" yaml:"name"`
	Color       string `json:"color" yaml:"color"`
	Description string `json:"description" yaml:"description"`
}

// String renders labelResult for human-mode output (used via fmt's %v).
func (r labelResult) String() string {
	return fmt.Sprintf("Name:        %s\nColor:       #%s\nDescription: %s", r.Name, r.Color, r.Description)
}

func newLabelResult(l *github.Label) labelResult {
	return labelResult{
		Name:        l.GetName(),
		Color:       l.GetColor(),
		Description: l.GetDescription(),
	}
}

// labelListResult is the human/JSON/YAML view of a label list; it
// implements output.Tabler for human-mode table rendering.
type labelListResult []labelResult

func newLabelListResult(labels []*github.Label) labelListResult {
	results := make(labelListResult, len(labels))
	for i, l := range labels {
		results[i] = newLabelResult(l)
	}
	return results
}

// Header implements output.Tabler.
func (l labelListResult) Header() []string {
	return []string{"NAME", "COLOR", "DESCRIPTION"}
}

// Rows implements output.Tabler.
func (l labelListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, "#" + r.Color, r.Description}
	}
	return rows
}
