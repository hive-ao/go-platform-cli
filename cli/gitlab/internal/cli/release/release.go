// @author Seok Kyun. Choi.
// @since 2026-07-26
package release

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// NewCommand returns the `release` command with its list/view/create/
// update subcommands. There is no delete.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "release",
		Short: "GitLab 릴리스를 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd())

	return cmd
}

func newClient(cmd *cobra.Command) (*gitlab.Client, *config.Config, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, nil, err
	}
	client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
	if err != nil {
		return nil, nil, err
	}
	return client, cfg, nil
}

// releaseResult is the human/JSON/YAML view of a single release.
type releaseResult struct {
	TagName     string `json:"tag_name" yaml:"tag_name"`
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	ReleasedAt  string `json:"released_at" yaml:"released_at"`
	URL         string `json:"web_url" yaml:"web_url"`
}

// String renders releaseResult for human-mode output.
func (r releaseResult) String() string {
	s := fmt.Sprintf(
		"Tag:         %s\nName:        %s\nReleased At: %s\nURL:         %s",
		r.TagName, r.Name, r.ReleasedAt, r.URL,
	)
	if r.Description != "" {
		s += fmt.Sprintf("\n\nDescription:\n%s", r.Description)
	}
	return s
}

func newReleaseResult(r *gitlab.Release) releaseResult {
	releasedAt := ""
	if r.ReleasedAt != nil {
		releasedAt = r.ReleasedAt.Format("2006-01-02 15:04:05")
	}
	return releaseResult{
		TagName:    r.TagName,
		Name:       r.Name,
		ReleasedAt: releasedAt,
		URL:        r.Links.Self,
	}
}

func newReleaseViewResult(r *gitlab.Release) releaseResult {
	res := newReleaseResult(r)
	res.Description = r.Description
	return res
}

// releaseListResult is the human/JSON/YAML view of a release list; it
// implements output.Tabler for human-mode table rendering.
type releaseListResult []releaseResult

func newReleaseListResult(releases []*gitlab.Release) releaseListResult {
	results := make(releaseListResult, len(releases))
	for i, r := range releases {
		results[i] = newReleaseResult(r)
	}
	return results
}

// Header implements output.Tabler.
func (l releaseListResult) Header() []string { return []string{"TAG", "NAME", "RELEASED AT"} }

// Rows implements output.Tabler.
func (l releaseListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.TagName, r.Name, r.ReleasedAt}
	}
	return rows
}
