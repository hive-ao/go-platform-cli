// @author Seok Kyun. Choi.
// @since 2026-07-13
package pipeline

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"
)

// NewCommand returns the `pipeline` command with its list/view/create/retry/
// cancel/test-report/job/schedule subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pipeline",
		Short: "GitLab 파이프라인을 조회·실행·재시도·취소한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newRetryCmd(), newCancelCmd(), newTestReportCmd(), newJobCmd(), newScheduleCmd())

	return cmd
}

func parseID(label, s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s는 숫자여야 합니다: %s", label, s)
	}
	return id, nil
}

// pipelineListItem is the human/JSON/YAML view of a single entry in a
// pipeline list (backed by the lighter gitlab.PipelineInfo — no duration).
type pipelineListItem struct {
	ID        int    `json:"id" yaml:"id"`
	Status    string `json:"status" yaml:"status"`
	Ref       string `json:"ref" yaml:"ref"`
	SHA       string `json:"sha" yaml:"sha"`
	Source    string `json:"source" yaml:"source"`
	UpdatedAt string `json:"updated_at" yaml:"updated_at"`
	URL       string `json:"url" yaml:"url"`
}

// pipelineListResult is the human/JSON/YAML view of a pipeline list; it
// implements output.Tabler for human-mode table rendering.
type pipelineListResult []pipelineListItem

func newPipelineListResult(pipelines []*gitlab.PipelineInfo, dateFormat string) pipelineListResult {
	results := make(pipelineListResult, len(pipelines))
	for i, p := range pipelines {
		updatedAt := ""
		if p.UpdatedAt != nil {
			updatedAt = p.UpdatedAt.Format(dateFormat)
		}
		results[i] = pipelineListItem{
			ID:        p.ID,
			Status:    p.Status,
			Ref:       p.Ref,
			SHA:       p.SHA,
			Source:    p.Source,
			UpdatedAt: updatedAt,
			URL:       p.WebURL,
		}
	}
	return results
}

// Header implements output.Tabler.
func (l pipelineListResult) Header() []string {
	return []string{"ID", "STATUS", "REF", "SOURCE", "UPDATED"}
}

// Rows implements output.Tabler.
func (l pipelineListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("#%d", r.ID), r.Status, r.Ref, r.Source, r.UpdatedAt}
	}
	return rows
}

// pipelineResult is the human/JSON/YAML view of a single pipeline.
type pipelineResult struct {
	ID        int    `json:"id" yaml:"id"`
	Status    string `json:"status" yaml:"status"`
	Ref       string `json:"ref" yaml:"ref"`
	SHA       string `json:"sha" yaml:"sha"`
	Source    string `json:"source" yaml:"source"`
	Duration  int    `json:"duration_seconds" yaml:"duration_seconds"`
	UpdatedAt string `json:"updated_at" yaml:"updated_at"`
	URL       string `json:"url" yaml:"url"`
}

// String renders pipelineResult for human-mode output (used via fmt's %v).
func (r pipelineResult) String() string {
	return fmt.Sprintf(
		"ID:       #%d\nStatus:   %s\nRef:      %s\nSHA:      %s\nSource:   %s\nDuration: %ds\nURL:      %s",
		r.ID, r.Status, r.Ref, r.SHA, r.Source, r.Duration, r.URL,
	)
}

func newPipelineResult(p *gitlab.Pipeline, dateFormat string) pipelineResult {
	updatedAt := ""
	if p.UpdatedAt != nil {
		updatedAt = p.UpdatedAt.Format(dateFormat)
	}
	return pipelineResult{
		ID:        p.ID,
		Status:    p.Status,
		Ref:       p.Ref,
		SHA:       p.SHA,
		Source:    p.Source,
		Duration:  p.Duration,
		UpdatedAt: updatedAt,
		URL:       p.WebURL,
	}
}

// jobResult is the human/JSON/YAML view of a single CI job.
type jobResult struct {
	ID           int    `json:"id" yaml:"id"`
	Name         string `json:"name" yaml:"name"`
	Stage        string `json:"stage" yaml:"stage"`
	Status       string `json:"status" yaml:"status"`
	AllowFailure bool   `json:"allow_failure" yaml:"allow_failure"`
	Duration     int    `json:"duration_seconds" yaml:"duration_seconds"`
	URL          string `json:"url" yaml:"url"`
}

// String renders jobResult for human-mode output (used via fmt's %v).
func (r jobResult) String() string {
	return fmt.Sprintf(
		"ID:            #%d\nName:          %s\nStage:         %s\nStatus:        %s\nAllow Failure: %t\nDuration:      %ds\nURL:           %s",
		r.ID, r.Name, r.Stage, r.Status, r.AllowFailure, r.Duration, r.URL,
	)
}

func newJobResult(j *gitlab.Job) jobResult {
	return jobResult{
		ID:           j.ID,
		Name:         j.Name,
		Stage:        j.Stage,
		Status:       j.Status,
		AllowFailure: j.AllowFailure,
		Duration:     int(j.Duration),
		URL:          j.WebURL,
	}
}

// jobListResult is the human/JSON/YAML view of a job list; it implements
// output.Tabler for human-mode table rendering.
type jobListResult []jobResult

func newJobListResult(jobs []*gitlab.Job) jobListResult {
	results := make(jobListResult, len(jobs))
	for i, j := range jobs {
		results[i] = newJobResult(j)
	}
	return results
}

// Header implements output.Tabler.
func (l jobListResult) Header() []string {
	return []string{"ID", "NAME", "STAGE", "STATUS", "DURATION"}
}

// Rows implements output.Tabler.
func (l jobListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("#%d", r.ID), r.Name, r.Stage, r.Status, fmt.Sprintf("%ds", r.Duration)}
	}
	return rows
}

// jobTraceResult is the human/JSON/YAML view of a job's log (trace).
type jobTraceResult struct {
	JobID   int    `json:"job_id" yaml:"job_id"`
	Content string `json:"content" yaml:"content"`
}

// String renders jobTraceResult for human-mode output — the raw log only,
// mirroring file.fileResult's "content as-is" convention.
func (r jobTraceResult) String() string {
	return r.Content
}
