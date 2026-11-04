// @author Seok Kyun. Choi.
// @since 2026-07-26
package milestone

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"
)

// NewCommand returns the `milestone` command with its list/view/create/
// update subcommands. There is no delete — close a milestone via `update
// --state close` instead.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "milestone",
		Short: "GitLab 프로젝트 마일스톤을 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd())

	return cmd
}

// milestoneResult is the human/JSON/YAML view of a single milestone.
type milestoneResult struct {
	ID          int    `json:"id" yaml:"id"`
	Title       string `json:"title" yaml:"title"`
	Description string `json:"description" yaml:"description"`
	State       string `json:"state" yaml:"state"`
	StartDate   string `json:"start_date" yaml:"start_date"`
	DueDate     string `json:"due_date" yaml:"due_date"`
	URL         string `json:"web_url" yaml:"web_url"`
}

// String renders milestoneResult for human-mode output.
func (r milestoneResult) String() string {
	return fmt.Sprintf(
		"ID:          #%d\nTitle:       %s\nState:       %s\nStart Date:  %s\nDue Date:    %s\nDescription: %s\nURL:         %s",
		r.ID, r.Title, r.State, r.StartDate, r.DueDate, r.Description, r.URL,
	)
}

func newMilestoneResult(m *gitlab.Milestone) milestoneResult {
	r := milestoneResult{
		ID:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		State:       m.State,
		URL:         m.WebURL,
	}
	if m.StartDate != nil {
		r.StartDate = m.StartDate.String()
	}
	if m.DueDate != nil {
		r.DueDate = m.DueDate.String()
	}
	return r
}

// milestoneListResult is the human/JSON/YAML view of a milestone list; it
// implements output.Tabler for human-mode table rendering.
type milestoneListResult []milestoneResult

func newMilestoneListResult(milestones []*gitlab.Milestone) milestoneListResult {
	results := make(milestoneListResult, len(milestones))
	for i, m := range milestones {
		results[i] = newMilestoneResult(m)
	}
	return results
}

// Header implements output.Tabler.
func (l milestoneListResult) Header() []string {
	return []string{"ID", "TITLE", "STATE", "DUE DATE"}
}

// Rows implements output.Tabler.
func (l milestoneListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("#%d", r.ID), r.Title, r.State, r.DueDate}
	}
	return rows
}
