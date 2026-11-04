// @author Seok Kyun. Choi.
// @since 2026-07-26
package commit

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
)

// compareResult is the human/JSON/YAML view of a branch comparison.
type compareResult struct {
	Commits []commitResult `json:"commits" yaml:"commits"`
	Diffs   []diffItem     `json:"diffs" yaml:"diffs"`
}

type diffItem struct {
	OldPath string `json:"old_path" yaml:"old_path"`
	NewPath string `json:"new_path" yaml:"new_path"`
}

// String renders compareResult for human-mode output.
func (r compareResult) String() string {
	s := fmt.Sprintf("Commits: %d\nFiles changed: %d\n\n", len(r.Commits), len(r.Diffs))
	for _, c := range r.Commits {
		s += fmt.Sprintf("- %s %s\n", c.ShortID, c.Title)
	}
	return s
}

func newCompareResult(c *gitlab.Compare) compareResult {
	commits := make([]commitResult, len(c.Commits))
	for i, cm := range c.Commits {
		commits[i] = newCommitResult(cm)
	}
	diffs := make([]diffItem, len(c.Diffs))
	for i, d := range c.Diffs {
		diffs[i] = diffItem{OldPath: d.OldPath, NewPath: d.NewPath}
	}
	return compareResult{Commits: commits, Diffs: diffs}
}

func newCompareCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "compare <from> <to>",
		Short: "두 ref(브랜치/태그/SHA)를 비교한다",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			c, err := api.CompareBranches(client, project, args[0], args[1])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCompareResult(c), nil)
		},
	}
}
