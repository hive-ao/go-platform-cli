// @author Seok Kyun. Choi.
// @since 2026-08-23
package tempo

import "github.com/spf13/cobra"

// NewCommand returns the `tempo` command with its search/trace/tags/
// tag-values subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tempo",
		Short: "Grafana에 연결된 Tempo 데이터소스의 트레이스를 조회한다",
	}

	cmd.AddCommand(newSearchCmd(), newTraceCmd(), newTagsCmd(), newTagValuesCmd())

	return cmd
}

// stringListResult is the human/JSON/YAML view of a flat string list (tag
// names, tag values). It implements output.Tabler for human-mode table
// rendering.
type stringListResult []string

// Header implements output.Tabler.
func (l stringListResult) Header() []string {
	return []string{"VALUE"}
}

// Rows implements output.Tabler.
func (l stringListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, v := range l {
		rows[i] = []string{v}
	}
	return rows
}
