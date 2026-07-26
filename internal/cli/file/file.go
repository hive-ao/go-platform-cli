// @author Seok Kyun. Choi.
// @since 2026-07-02
package file

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewCommand returns the `file` command with its subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "file",
		Short: "GitLab 저장소 파일을 조회한다",
	}

	cmd.AddCommand(newGetCmd(), newTreeCmd())

	return cmd
}

// fileResult is the human/JSON/YAML view of a fetched file.
type fileResult struct {
	Path    string `json:"path" yaml:"path"`
	Ref     string `json:"ref" yaml:"ref"`
	Content string `json:"content" yaml:"content"`
}

// String renders fileResult for human-mode output.
func (r fileResult) String() string {
	return fmt.Sprintf("# %s @ %s\n\n%s", r.Path, r.Ref, r.Content)
}
