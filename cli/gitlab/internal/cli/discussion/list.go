// @author Seok Kyun. Choi.
// @since 2026-07-02
package discussion

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/output"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <mr-iid>",
		Short: "MR 인라인 코드리뷰 댓글 목록을 조회한다",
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
			iid, err := parseInt("MR IID", args[0])
			if err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			items, err := api.ListDiscussions(client, project, iid)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, discussionListResult(items), nil)
		},
	}
}

// discussionListResult is the human/JSON/YAML view of a discussion list.
type discussionListResult []api.DiscussionItem

// Header implements output.Tabler for human-mode table rendering.
func (r discussionListResult) Header() []string {
	return []string{"ID", "FILE", "LINE", "RESOLVED", "AUTHOR", "BODY"}
}

// Rows implements output.Tabler for human-mode table rendering.
func (r discussionListResult) Rows() [][]string {
	rows := make([][]string, len(r))
	for i, d := range r {
		resolved := "✗"
		if !d.Resolvable {
			resolved = "-"
		} else if d.Resolved {
			resolved = "✓"
		}
		body := d.Body
		if idx := strings.Index(body, "\n"); idx >= 0 {
			body = body[:idx]
		}
		if len([]rune(body)) > 50 {
			body = string([]rune(body)[:50]) + "…"
		}
		rows[i] = []string{
			d.ID[:16] + "...",
			fileLabel(d.File),
			lineLabel(d.Line),
			resolved,
			d.Author,
			body,
		}
	}
	return rows
}

var _ output.Tabler = discussionListResult{}

func fileLabel(path string) string {
	if path == "" {
		return "(general)"
	}
	parts := strings.Split(path, "/")
	return parts[len(parts)-1]
}

func lineLabel(line int) string {
	if line == 0 {
		return "-"
	}
	return fmt.Sprintf("%d", line)
}
