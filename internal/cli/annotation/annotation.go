// @author Seok Kyun. Choi.
// @since 2026-08-23
package annotation

import (
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana"
)

// NewCommand returns the `annotation` command with its list/tags
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "annotation",
		Short: "Grafana 주석(annotation)을 조회한다",
	}

	cmd.AddCommand(newListCmd(), newTagsCmd())

	return cmd
}

// annotationItem is the human/JSON/YAML view of a single annotation. Time
// is rendered as RFC3339 (milliseconds since epoch in the API) — always
// full precision, matching loki's rationale for not following
// cfg.Output.DateFormat.
type annotationItem struct {
	ID   int64    `json:"id" yaml:"id"`
	Time string   `json:"time" yaml:"time"`
	Text string   `json:"text" yaml:"text"`
	Tags []string `json:"tags,omitempty" yaml:"tags,omitempty"`
}

// annotationListResult is the human/JSON/YAML view of `annotation list`. It
// implements output.Tabler for human-mode table rendering.
type annotationListResult []annotationItem

func newAnnotationListResult(annotations []api.Annotation) annotationListResult {
	items := make(annotationListResult, len(annotations))
	for i, a := range annotations {
		items[i] = annotationItem{
			ID:   a.ID,
			Time: time.UnixMilli(a.Time).UTC().Format(time.RFC3339),
			Text: a.Text,
			Tags: a.Tags,
		}
	}
	return items
}

// Header implements output.Tabler.
func (l annotationListResult) Header() []string {
	return []string{"ID", "TIME", "TAGS", "TEXT"}
}

// Rows implements output.Tabler.
func (l annotationListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, a := range l {
		rows[i] = []string{strconv.FormatInt(a.ID, 10), a.Time, strings.Join(a.Tags, ","), a.Text}
	}
	return rows
}
