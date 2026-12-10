// Package release lists, views, creates, edits GitHub Releases and uploads assets.
// There is no delete; replacing an existing asset (upload --clobber) deletes
// the old one and is closed by default (pkg/guard).
package release

import (
	"fmt"
	"strconv"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// NewCommand returns the `release` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "release",
		Short: "GitHub Release를 조회·생성하고 자산을 올린다 (삭제 없음)",
	}
	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newEditCmd(), newUploadCmd())
	return cmd
}

type assetResult struct {
	Name          string `json:"name" yaml:"name"`
	Size          int    `json:"size" yaml:"size"`
	DownloadCount int    `json:"download_count" yaml:"download_count"`
	URL           string `json:"url" yaml:"url"`
}

type releaseResult struct {
	ID          int64         `json:"id" yaml:"id"`
	Tag         string        `json:"tag" yaml:"tag"`
	Name        string        `json:"name" yaml:"name"`
	Draft       bool          `json:"draft" yaml:"draft"`
	Prerelease  bool          `json:"prerelease" yaml:"prerelease"`
	CreatedAt   string        `json:"created_at" yaml:"created_at"`
	PublishedAt string        `json:"published_at,omitempty" yaml:"published_at,omitempty"`
	URL         string        `json:"url" yaml:"url"`
	Body        string        `json:"body,omitempty" yaml:"body,omitempty"`
	Assets      []assetResult `json:"assets" yaml:"assets"`
}

func newReleaseResult(r *github.RepositoryRelease, withBody bool) releaseResult {
	out := releaseResult{
		ID: r.GetID(), Tag: r.GetTagName(), Name: r.GetName(), Draft: r.GetDraft(), Prerelease: r.GetPrerelease(),
		URL: r.GetHTMLURL(), Assets: []assetResult{},
	}
	if t := r.CreatedAt; t != nil {
		out.CreatedAt = t.UTC().Format("2006-01-02T15:04:05Z")
	}
	if t := r.PublishedAt; t != nil {
		out.PublishedAt = t.UTC().Format("2006-01-02T15:04:05Z")
	}
	if withBody {
		out.Body = r.GetBody()
	}
	for _, a := range r.Assets {
		out.Assets = append(out.Assets, assetResult{Name: a.GetName(), Size: a.GetSize(), DownloadCount: a.GetDownloadCount(), URL: a.GetBrowserDownloadURL()})
	}
	return out
}

// String renders a release for people.
func (r releaseResult) String() string {
	s := fmt.Sprintf("Tag:        %s\nName:       %s\nDraft:      %t\nPrerelease: %t\nCreated:    %s\nURL:        %s\nAssets:     %d",
		r.Tag, r.Name, r.Draft, r.Prerelease, r.CreatedAt, r.URL, len(r.Assets))
	for _, a := range r.Assets {
		s += fmt.Sprintf("\n  - %s (%d bytes, %d downloads)", a.Name, a.Size, a.DownloadCount)
	}
	if r.Body != "" {
		s += "\n\n" + r.Body
	}
	return s
}

type releaseListResult []releaseResult

// Header implements output.Tabler.
func (l releaseListResult) Header() []string {
	return []string{"TAG", "NAME", "DRAFT", "PRERELEASE", "ASSETS", "CREATED"}
}

// Rows implements output.Tabler.
func (l releaseListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Tag, r.Name, strconv.FormatBool(r.Draft), strconv.FormatBool(r.Prerelease), strconv.Itoa(len(r.Assets)), r.CreatedAt}
	}
	return rows
}
