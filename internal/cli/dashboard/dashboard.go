// @author Seok Kyun. Choi.
// @since 2026-07-19
package dashboard

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana"
)

// NewCommand returns the `dashboard` command with its list/view subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dashboard",
		Short: "Grafana 대시보드를 조회한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd())

	return cmd
}

// dashboardListItem is the human/JSON/YAML view of a single entry in a
// dashboard search result.
type dashboardListItem struct {
	UID         string   `json:"uid" yaml:"uid"`
	Title       string   `json:"title" yaml:"title"`
	Tags        []string `json:"tags" yaml:"tags"`
	FolderTitle string   `json:"folder_title" yaml:"folder_title"`
	URL         string   `json:"url" yaml:"url"`
}

// dashboardListResult is the human/JSON/YAML view of a dashboard search
// result; it implements output.Tabler for human-mode table rendering.
type dashboardListResult []dashboardListItem

func newDashboardListResult(results []grafana.DashboardSearchResult) dashboardListResult {
	items := make(dashboardListResult, len(results))
	for i, r := range results {
		items[i] = dashboardListItem{
			UID:         r.UID,
			Title:       r.Title,
			Tags:        r.Tags,
			FolderTitle: r.FolderTitle,
			URL:         r.URL,
		}
	}
	return items
}

// Header implements output.Tabler.
func (l dashboardListResult) Header() []string {
	return []string{"UID", "TITLE", "FOLDER", "TAGS"}
}

// Rows implements output.Tabler.
func (l dashboardListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.UID, r.Title, r.FolderTitle, strings.Join(r.Tags, ",")}
	}
	return rows
}

// dashboardResult is the human/JSON/YAML view of a single dashboard. Model
// is decoded into a generic map so it renders correctly in both JSON and
// YAML (unlike json.RawMessage, which yaml.v3 would base64-encode).
type dashboardResult struct {
	UID       string `json:"uid" yaml:"uid"`
	Title     string `json:"title" yaml:"title"`
	Slug      string `json:"slug" yaml:"slug"`
	FolderUID string `json:"folder_uid" yaml:"folder_uid"`
	Version   int    `json:"version" yaml:"version"`
	URL       string `json:"url" yaml:"url"`
	Model     any    `json:"model" yaml:"model"`
}

// String renders dashboardResult for human-mode output (used via fmt's %v).
// The full JSON model is large, so human mode shows only the summary and
// points to --json for the rest.
func (r dashboardResult) String() string {
	return fmt.Sprintf(
		"UID:        %s\nTitle:      %s\nSlug:       %s\nFolder UID: %s\nVersion:    %d\nURL:        %s\n(전체 JSON 모델은 --json 참고)",
		r.UID, r.Title, r.Slug, r.FolderUID, r.Version, r.URL,
	)
}

func newDashboardResult(uid string, d *grafana.Dashboard) (dashboardResult, error) {
	var model map[string]any
	if err := json.Unmarshal(d.Model, &model); err != nil {
		return dashboardResult{}, fmt.Errorf("대시보드 모델을 파싱할 수 없습니다: %w", err)
	}
	title, _ := model["title"].(string)

	return dashboardResult{
		UID:       uid,
		Title:     title,
		Slug:      d.Meta.Slug,
		FolderUID: d.Meta.FolderUID,
		Version:   d.Meta.Version,
		URL:       d.Meta.URL,
		Model:     model,
	}, nil
}
