// @author Seok Kyun. Choi.
// @since 2026-08-23
package annotation

import (
	"strconv"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

// tagListResult is the human/JSON/YAML view of `annotation tags`. It
// implements output.Tabler for human-mode table rendering.
type tagListResult []api.AnnotationTag

// Header implements output.Tabler.
func (l tagListResult) Header() []string {
	return []string{"TAG", "COUNT"}
}

// Rows implements output.Tabler.
func (l tagListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, t := range l {
		rows[i] = []string{t.Tag, strconv.FormatInt(t.Count, 10)}
	}
	return rows
}

func newTagsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tags",
		Short: "주석 태그 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			tags, err := client.ListAnnotationTags()
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, tagListResult(tags), nil)
		},
	}
}
