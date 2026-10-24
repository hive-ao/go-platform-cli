// @author Seok Kyun. Choi.
// @since 2026-07-13
package workflow

import (
	"fmt"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// NewCommand returns the `workflow` command with its list, run, enable and disable subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workflow",
		Short: "GitHub Actions 워크플로우를 조회·실행·활성화/비활성화한다",
	}

	cmd.AddCommand(newListCmd(), newRunCmd(), newToggleCmd(true), newToggleCmd(false))

	return cmd
}

// workflowResult is the human/JSON/YAML view of a single workflow
// definition (.github/workflows/*.yml).
type workflowResult struct {
	ID    int64  `json:"id" yaml:"id"`
	Name  string `json:"name" yaml:"name"`
	Path  string `json:"path" yaml:"path"`
	State string `json:"state" yaml:"state"`
	URL   string `json:"url" yaml:"url"`
}

func newWorkflowResult(w *github.Workflow) workflowResult {
	return workflowResult{
		ID:    w.GetID(),
		Name:  w.GetName(),
		Path:  w.GetPath(),
		State: w.GetState(),
		URL:   w.GetHTMLURL(),
	}
}

// workflowListResult is the human/JSON/YAML view of a workflow list; it
// implements output.Tabler for human-mode table rendering.
type workflowListResult []workflowResult

func newWorkflowListResult(workflows []*github.Workflow) workflowListResult {
	results := make(workflowListResult, len(workflows))
	for i, w := range workflows {
		results[i] = newWorkflowResult(w)
	}
	return results
}

// Header implements output.Tabler.
func (l workflowListResult) Header() []string {
	return []string{"ID", "NAME", "PATH", "STATE"}
}

// Rows implements output.Tabler.
func (l workflowListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("%d", r.ID), r.Name, r.Path, r.State}
	}
	return rows
}
