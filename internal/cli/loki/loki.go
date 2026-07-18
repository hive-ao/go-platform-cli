// @author Seok Kyun. Choi.
// @since 2026-07-19
package loki

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana"
)

// NewCommand returns the `loki` command with its query-range/query/labels/
// label-values subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "loki",
		Short: "Grafana에 연결된 Loki 데이터소스의 로그를 조회한다",
	}

	cmd.AddCommand(newQueryRangeCmd(), newQueryCmd(), newLabelsCmd(), newLabelValuesCmd())

	return cmd
}

// logEntry is the human/JSON/YAML view of a single Loki log line. Timestamp
// always uses full nanosecond precision (RFC3339Nano) regardless of
// cfg.Output.DateFormat — log ordering needs sub-second precision that the
// CLI's default "2006-01-02 15:04" format would lose.
type logEntry struct {
	Timestamp string            `json:"timestamp" yaml:"timestamp"`
	Labels    map[string]string `json:"labels" yaml:"labels"`
	Line      string            `json:"line" yaml:"line"`
}

// logEntryList is the human/JSON/YAML view of a Loki query result,
// flattened out of its per-stream grouping and sorted chronologically. It
// implements output.Tabler for human-mode table rendering.
type logEntryList []logEntry

func newLogEntryList(result *grafana.LokiQueryResult) (logEntryList, error) {
	var entries logEntryList
	for _, stream := range result.Data.Result {
		for _, v := range stream.Values {
			ns, err := strconv.ParseInt(v[0], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("Loki 타임스탬프를 파싱할 수 없습니다 (%s): %w", v[0], err)
			}
			entries = append(entries, logEntry{
				Timestamp: time.Unix(0, ns).UTC().Format(time.RFC3339Nano),
				Labels:    stream.Stream,
				Line:      v[1],
			})
		}
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].Timestamp < entries[j].Timestamp })

	return entries, nil
}

// Header implements output.Tabler.
func (l logEntryList) Header() []string {
	return []string{"TIME", "LABELS", "LINE"}
}

// Rows implements output.Tabler.
func (l logEntryList) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, e := range l {
		rows[i] = []string{e.Timestamp, formatLabels(e.Labels), e.Line}
	}
	return rows
}

func formatLabels(labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s=%s", k, labels[k])
	}
	return strings.Join(parts, ",")
}

// stringListResult is the human/JSON/YAML view of a flat string list (Loki
// label names or label values). It implements output.Tabler for human-mode
// table rendering.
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
