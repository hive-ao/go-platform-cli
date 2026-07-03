// @author Seok Kyun. Choi.
// @since 2026-07-03
package wiki

import "github.com/spf13/cobra"

// NewCommand returns the `wiki` command with its create/update subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wiki",
		Short: "두레이 위키 페이지를 등록·수정한다",
	}

	cmd.AddCommand(newCreateCmd(), newUpdateCmd())

	return cmd
}

// pageResult is the human/JSON/YAML view of a created or updated wiki page.
type pageResult struct {
	PageID string `json:"pageId" yaml:"pageId"`
	URL    string `json:"url,omitempty" yaml:"url,omitempty"`
}

// String renders pageResult for human-mode output.
func (r pageResult) String() string {
	if r.URL != "" {
		return r.PageID + "\n" + r.URL
	}
	return r.PageID
}
