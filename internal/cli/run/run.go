// @author Seok Kyun. Choi.
// @since 2026-07-13
package run

import (
	"fmt"
	"strconv"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// NewCommand returns the `run` command with its list/view/rerun/cancel/job
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run",
		Short: "GitHub Actions 워크플로우 실행을 조회·재시도·취소한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newRerunCmd(), newCancelCmd(), newJobCmd())

	return cmd
}

func parseID(label, s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s는 숫자여야 합니다: %s", label, s)
	}
	return id, nil
}

// runResult is the human/JSON/YAML view of a single workflow run.
type runResult struct {
	ID         int64  `json:"id" yaml:"id"`
	Name       string `json:"name" yaml:"name"`
	Status     string `json:"status" yaml:"status"`
	Conclusion string `json:"conclusion" yaml:"conclusion"`
	Branch     string `json:"branch" yaml:"branch"`
	Event      string `json:"event" yaml:"event"`
	URL        string `json:"url" yaml:"url"`
}

// String renders runResult for human-mode output (used via fmt's %v).
func (r runResult) String() string {
	return fmt.Sprintf(
		"ID:         %d\nName:       %s\nStatus:     %s\nConclusion: %s\nBranch:     %s\nEvent:      %s\nURL:        %s",
		r.ID, r.Name, r.Status, r.Conclusion, r.Branch, r.Event, r.URL,
	)
}

func newRunResult(w *github.WorkflowRun) runResult {
	return runResult{
		ID:         w.GetID(),
		Name:       w.GetName(),
		Status:     w.GetStatus(),
		Conclusion: w.GetConclusion(),
		Branch:     w.GetHeadBranch(),
		Event:      w.GetEvent(),
		URL:        w.GetHTMLURL(),
	}
}

// runListResult is the human/JSON/YAML view of a workflow run list; it
// implements output.Tabler for human-mode table rendering.
type runListResult []runResult

func newRunListResult(runs []*github.WorkflowRun) runListResult {
	results := make(runListResult, len(runs))
	for i, w := range runs {
		results[i] = newRunResult(w)
	}
	return results
}

// Header implements output.Tabler.
func (l runListResult) Header() []string {
	return []string{"ID", "NAME", "STATUS", "CONCLUSION", "BRANCH", "EVENT"}
}

// Rows implements output.Tabler.
func (l runListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("%d", r.ID), r.Name, r.Status, r.Conclusion, r.Branch, r.Event}
	}
	return rows
}

// jobResult is the human/JSON/YAML view of a single workflow job.
type jobResult struct {
	ID         int64  `json:"id" yaml:"id"`
	Name       string `json:"name" yaml:"name"`
	Status     string `json:"status" yaml:"status"`
	Conclusion string `json:"conclusion" yaml:"conclusion"`
	URL        string `json:"url" yaml:"url"`
}

// String renders jobResult for human-mode output (used via fmt's %v).
func (r jobResult) String() string {
	return fmt.Sprintf(
		"ID:         %d\nName:       %s\nStatus:     %s\nConclusion: %s\nURL:        %s",
		r.ID, r.Name, r.Status, r.Conclusion, r.URL,
	)
}

func newJobResult(j *github.WorkflowJob) jobResult {
	return jobResult{
		ID:         j.GetID(),
		Name:       j.GetName(),
		Status:     j.GetStatus(),
		Conclusion: j.GetConclusion(),
		URL:        j.GetHTMLURL(),
	}
}

// jobListResult is the human/JSON/YAML view of a job list; it implements
// output.Tabler for human-mode table rendering.
type jobListResult []jobResult

func newJobListResult(jobs []*github.WorkflowJob) jobListResult {
	results := make(jobListResult, len(jobs))
	for i, j := range jobs {
		results[i] = newJobResult(j)
	}
	return results
}

// Header implements output.Tabler.
func (l jobListResult) Header() []string {
	return []string{"ID", "NAME", "STATUS", "CONCLUSION"}
}

// Rows implements output.Tabler.
func (l jobListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("%d", r.ID), r.Name, r.Status, r.Conclusion}
	}
	return rows
}

// jobLogResult is the human/JSON/YAML view of a job's log content.
type jobLogResult struct {
	JobID   int64  `json:"job_id" yaml:"job_id"`
	Content string `json:"content" yaml:"content"`
}

// String renders jobLogResult for human-mode output — the raw log only,
// mirroring file.fileResult's "content as-is" convention.
func (r jobLogResult) String() string {
	return r.Content
}
