// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"fmt"
	"strings"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newDiffCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diff <number>",
		Short: "PR 변경 파일과 diff를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			number, err := parseNumber("PR 번호", args[0])
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			files, resp, err := api.ListPullRequestFiles(cmd.Context(), client, api.ListPullRequestFilesInput{
				Owner:   owner,
				Repo:    name,
				Number:  number,
				Page:    page,
				PerPage: perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Page: resp.NextPage, PerPage: perPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newPRDiffResult(files), meta)
		},
	}

	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 50, "페이지당 항목 수 (최대 100)")

	return cmd
}

// prDiffChange is the human/JSON/YAML view of a single changed file.
// go-github's CommitFile already includes a per-file unified diff (Patch),
// so unlike go-gitlab-cli's mr diff, no separate diff_refs lookup is needed
// to build `pr review create --comment` inputs (see docs/design.md).
type prDiffChange struct {
	Path      string `json:"path" yaml:"path"`
	Status    string `json:"status" yaml:"status"`
	Additions int    `json:"additions" yaml:"additions"`
	Deletions int    `json:"deletions" yaml:"deletions"`
	Patch     string `json:"patch" yaml:"patch"`
}

// prDiffResult is the human/JSON/YAML view of a PR's changed files.
type prDiffResult []prDiffChange

func newPRDiffResult(files []*github.CommitFile) prDiffResult {
	changes := make(prDiffResult, len(files))
	for i, f := range files {
		changes[i] = prDiffChange{
			Path:      f.GetFilename(),
			Status:    f.GetStatus(),
			Additions: f.GetAdditions(),
			Deletions: f.GetDeletions(),
			Patch:     f.GetPatch(),
		}
	}
	return changes
}

// String renders prDiffResult for human-mode output.
func (r prDiffResult) String() string {
	var sb strings.Builder
	for _, c := range r {
		fmt.Fprintf(&sb, "--- %s (%s, +%d -%d)\n%s\n", c.Path, c.Status, c.Additions, c.Deletions, c.Patch)
	}
	return strings.TrimRight(sb.String(), "\n")
}
