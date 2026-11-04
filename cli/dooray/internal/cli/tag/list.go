// @author Seok Kyun. Choi.
// @since 2026-07-04
package tag

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// listItem is the human/JSON/YAML view of one tag in `tag list`.
type listItem struct {
	ID        string `json:"id" yaml:"id"`
	Name      string `json:"name" yaml:"name"`
	Color     string `json:"color,omitempty" yaml:"color,omitempty"`
	GroupID   string `json:"groupId,omitempty" yaml:"groupId,omitempty"`
	GroupName string `json:"groupName,omitempty" yaml:"groupName,omitempty"`
}

// listResult implements output.Tabler for human-mode table rendering. The
// GROUP_ID column is surfaced deliberately: it is the only discovery path
// for the group ID that `tag group update` needs.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "NAME", "COLOR", "GROUP_ID"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.Name, r.Color, r.GroupID}
	}
	return rows
}

func newItem(t dooray.Tag) listItem {
	item := listItem{ID: t.ID, Name: t.Name, Color: t.Color}
	if t.TagGroup != nil {
		item.GroupID = t.TagGroup.ID
		item.GroupName = t.TagGroup.Name
	}
	return item
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "프로젝트 태그 목록을 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}

			page, _ := cmd.Flags().GetInt("page")
			size, _ := cmd.Flags().GetInt("size")

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			tags, total, err := client.ListTags(info.ID, page, size)
			if err != nil {
				return err
			}

			result := make(listResult, len(tags))
			for i, t := range tags {
				result[i] = newItem(t)
			}

			meta := &cliutil.Meta{Total: total, Page: page, PerPage: size}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, meta)
		},
	}

	cmd.Flags().Int("page", 0, "페이지 번호 (0-base)")
	cmd.Flags().Int("size", 20, "페이지 크기 (최대 100)")

	return cmd
}
