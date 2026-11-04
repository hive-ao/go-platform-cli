// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newDiffCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "diff <iid>",
		Short: "MR 변경 코드를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			iid, err := parseIID(args[0])
			if err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			d, err := api.GetMergeRequestDiffs(client, project, iid)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMRDiffResult(d), nil)
		},
	}
}

// mrDiffResult is the human/JSON/YAML view of an MR diff.
type mrDiffResult struct {
	DiffRefs api.DiffRefs   `json:"diff_refs" yaml:"diff_refs"`
	Changes  []mrDiffChange `json:"changes" yaml:"changes"`
}

// mrDiffChange is the human/JSON/YAML view of a single file change.
type mrDiffChange struct {
	OldPath     string `json:"old_path" yaml:"old_path"`
	NewPath     string `json:"new_path" yaml:"new_path"`
	NewFile     bool   `json:"new_file" yaml:"new_file"`
	RenamedFile bool   `json:"renamed_file" yaml:"renamed_file"`
	DeletedFile bool   `json:"deleted_file" yaml:"deleted_file"`
	Diff        string `json:"diff" yaml:"diff"`
}

// String renders mrDiffResult for human-mode output.
func (r mrDiffResult) String() string {
	var sb strings.Builder
	for _, c := range r.Changes {
		fmt.Fprintf(&sb, "--- %s\n+++ %s\n%s\n", c.OldPath, c.NewPath, c.Diff)
	}
	return strings.TrimRight(sb.String(), "\n")
}

func newMRDiffResult(d *api.MRDiff) mrDiffResult {
	changes := make([]mrDiffChange, len(d.Changes))
	for i, c := range d.Changes {
		changes[i] = mrDiffChange{
			OldPath:     c.OldPath,
			NewPath:     c.NewPath,
			NewFile:     c.NewFile,
			RenamedFile: c.RenamedFile,
			DeletedFile: c.DeletedFile,
			Diff:        c.Diff,
		}
	}
	return mrDiffResult{DiffRefs: d.DiffRefs, Changes: changes}
}
