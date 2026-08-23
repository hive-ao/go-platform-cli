// @author Seok Kyun. Choi.
// @since 2026-08-23
package topic

import (
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/kafka"
)

// NewCommand returns the `topic` command with its list/view/config/offsets
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "topic",
		Short: "Kafka 토픽을 조회한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newConfigCmd(), newOffsetsCmd())

	return cmd
}

// topicListItem is the human/JSON/YAML view of a single entry in a topic
// list.
type topicListItem struct {
	Name              string `json:"name" yaml:"name"`
	Internal          bool   `json:"internal" yaml:"internal"`
	PartitionCount    int    `json:"partition_count" yaml:"partition_count"`
	ReplicationFactor int    `json:"replication_factor" yaml:"replication_factor"`
}

// topicListResult is the human/JSON/YAML view of `topic list`. It
// implements output.Tabler for human-mode table rendering.
type topicListResult []topicListItem

func newTopicListResult(topics []api.TopicSummary) topicListResult {
	items := make(topicListResult, len(topics))
	for i, t := range topics {
		items[i] = topicListItem{Name: t.Name, Internal: t.Internal, PartitionCount: t.PartitionCount, ReplicationFactor: t.ReplicationFactor}
	}
	return items
}

// Header implements output.Tabler.
func (l topicListResult) Header() []string {
	return []string{"NAME", "PARTITIONS", "REPLICATION_FACTOR", "INTERNAL"}
}

// Rows implements output.Tabler.
func (l topicListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, t := range l {
		rows[i] = []string{t.Name, strconv.Itoa(t.PartitionCount), strconv.Itoa(t.ReplicationFactor), strconv.FormatBool(t.Internal)}
	}
	return rows
}

// partitionRow is the human/JSON/YAML view of a single partition's
// leader/replica state.
type partitionRow struct {
	Partition       int32   `json:"partition" yaml:"partition"`
	Leader          int32   `json:"leader" yaml:"leader"`
	Replicas        []int32 `json:"replicas" yaml:"replicas"`
	ISR             []int32 `json:"isr" yaml:"isr"`
	OfflineReplicas []int32 `json:"offline_replicas,omitempty" yaml:"offline_replicas,omitempty"`
}

// topicViewResult is the human/JSON/YAML view of `topic view`. It
// implements output.Tabler for human-mode table rendering (one row per
// partition).
type topicViewResult struct {
	Name       string         `json:"name" yaml:"name"`
	Internal   bool           `json:"internal" yaml:"internal"`
	Partitions []partitionRow `json:"partitions" yaml:"partitions"`
}

func newTopicViewResult(detail *api.TopicDetail) topicViewResult {
	partitions := make([]partitionRow, len(detail.Partitions))
	for i, p := range detail.Partitions {
		partitions[i] = partitionRow{Partition: p.Partition, Leader: p.Leader, Replicas: p.Replicas, ISR: p.ISR, OfflineReplicas: p.OfflineReplicas}
	}
	return topicViewResult{Name: detail.Name, Internal: detail.Internal, Partitions: partitions}
}

// Header implements output.Tabler.
func (r topicViewResult) Header() []string {
	return []string{"PARTITION", "LEADER", "REPLICAS", "ISR"}
}

// Rows implements output.Tabler.
func (r topicViewResult) Rows() [][]string {
	rows := make([][]string, len(r.Partitions))
	for i, p := range r.Partitions {
		rows[i] = []string{strconv.FormatInt(int64(p.Partition), 10), strconv.FormatInt(int64(p.Leader), 10), joinInt32(p.Replicas), joinInt32(p.ISR)}
	}
	return rows
}

func joinInt32(vs []int32) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = strconv.FormatInt(int64(v), 10)
	}
	return strings.Join(parts, ",")
}

// configEntryRow is the human/JSON/YAML view of a single topic config
// entry.
type configEntryRow struct {
	Key       string `json:"key" yaml:"key"`
	Value     string `json:"value,omitempty" yaml:"value,omitempty"`
	Sensitive bool   `json:"sensitive" yaml:"sensitive"`
	Source    string `json:"source" yaml:"source"`
}

// topicConfigResult is the human/JSON/YAML view of `topic config`. It
// implements output.Tabler for human-mode table rendering.
type topicConfigResult []configEntryRow

func newTopicConfigResult(entries []api.ConfigEntry) topicConfigResult {
	items := make(topicConfigResult, len(entries))
	for i, e := range entries {
		items[i] = configEntryRow{Key: e.Key, Value: e.Value, Sensitive: e.Sensitive, Source: e.Source}
	}
	return items
}

// Header implements output.Tabler.
func (l topicConfigResult) Header() []string {
	return []string{"KEY", "VALUE", "SOURCE"}
}

// Rows implements output.Tabler.
func (l topicConfigResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, e := range l {
		value := e.Value
		if e.Sensitive {
			value = "(sensitive)"
		}
		rows[i] = []string{e.Key, value, e.Source}
	}
	return rows
}

// partitionOffsetsRow is the human/JSON/YAML view of a single partition's
// start/end offsets.
type partitionOffsetsRow struct {
	Partition   int32 `json:"partition" yaml:"partition"`
	StartOffset int64 `json:"start_offset" yaml:"start_offset"`
	EndOffset   int64 `json:"end_offset" yaml:"end_offset"`
}

// topicOffsetsResult is the human/JSON/YAML view of `topic offsets`. It
// implements output.Tabler for human-mode table rendering.
type topicOffsetsResult []partitionOffsetsRow

func newTopicOffsetsResult(offsets []api.PartitionOffsets) topicOffsetsResult {
	items := make(topicOffsetsResult, len(offsets))
	for i, o := range offsets {
		items[i] = partitionOffsetsRow{Partition: o.Partition, StartOffset: o.StartOffset, EndOffset: o.EndOffset}
	}
	return items
}

// Header implements output.Tabler.
func (l topicOffsetsResult) Header() []string {
	return []string{"PARTITION", "START_OFFSET", "END_OFFSET"}
}

// Rows implements output.Tabler.
func (l topicOffsetsResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, o := range l {
		rows[i] = []string{strconv.FormatInt(int64(o.Partition), 10), strconv.FormatInt(o.StartOffset, 10), strconv.FormatInt(o.EndOffset, 10)}
	}
	return rows
}
