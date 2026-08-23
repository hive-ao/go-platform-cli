// @author Seok Kyun. Choi.
// @since 2026-08-23
package group

import (
	"strconv"

	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/kafka"
)

// NewCommand returns the `group` command with its list/view subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group",
		Short: "Kafka 컨슈머 그룹을 조회한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd())

	return cmd
}

// groupListItem is the human/JSON/YAML view of a single entry in a group
// list.
type groupListItem struct {
	Name         string `json:"name" yaml:"name"`
	State        string `json:"state" yaml:"state"`
	ProtocolType string `json:"protocol_type" yaml:"protocol_type"`
}

// groupListResult is the human/JSON/YAML view of `group list`. It
// implements output.Tabler for human-mode table rendering.
type groupListResult []groupListItem

func newGroupListResult(groups []api.GroupSummary) groupListResult {
	items := make(groupListResult, len(groups))
	for i, g := range groups {
		items[i] = groupListItem{Name: g.Name, State: g.State, ProtocolType: g.ProtocolType}
	}
	return items
}

// Header implements output.Tabler.
func (l groupListResult) Header() []string {
	return []string{"NAME", "STATE", "PROTOCOL_TYPE"}
}

// Rows implements output.Tabler.
func (l groupListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, g := range l {
		rows[i] = []string{g.Name, g.State, g.ProtocolType}
	}
	return rows
}

// memberRow is the human/JSON/YAML view of a single consumer group member.
type memberRow struct {
	MemberID   string `json:"member_id" yaml:"member_id"`
	ClientID   string `json:"client_id" yaml:"client_id"`
	ClientHost string `json:"client_host" yaml:"client_host"`
}

// partitionLagRow is the human/JSON/YAML view of a single partition's
// consumer-group lag.
type partitionLagRow struct {
	Topic         string `json:"topic" yaml:"topic"`
	Partition     int32  `json:"partition" yaml:"partition"`
	CurrentOffset int64  `json:"current_offset" yaml:"current_offset"`
	LogEndOffset  int64  `json:"log_end_offset" yaml:"log_end_offset"`
	Lag           int64  `json:"lag" yaml:"lag"`
}

// groupViewResult is the human/JSON/YAML view of `group view`. It
// implements output.Tabler for human-mode table rendering (one row per
// partition's lag; members are available via --json/--yaml).
type groupViewResult struct {
	Name         string            `json:"name" yaml:"name"`
	State        string            `json:"state" yaml:"state"`
	ProtocolType string            `json:"protocol_type" yaml:"protocol_type"`
	Members      []memberRow       `json:"members" yaml:"members"`
	Lags         []partitionLagRow `json:"lags" yaml:"lags"`
}

func newGroupViewResult(detail *api.GroupDetail) groupViewResult {
	members := make([]memberRow, len(detail.Members))
	for i, m := range detail.Members {
		members[i] = memberRow{MemberID: m.MemberID, ClientID: m.ClientID, ClientHost: m.ClientHost}
	}
	lags := make([]partitionLagRow, len(detail.Lags))
	for i, l := range detail.Lags {
		lags[i] = partitionLagRow{Topic: l.Topic, Partition: l.Partition, CurrentOffset: l.CurrentOffset, LogEndOffset: l.LogEndOffset, Lag: l.Lag}
	}
	return groupViewResult{Name: detail.Name, State: detail.State, ProtocolType: detail.ProtocolType, Members: members, Lags: lags}
}

// Header implements output.Tabler.
func (r groupViewResult) Header() []string {
	return []string{"TOPIC", "PARTITION", "CURRENT_OFFSET", "LOG_END_OFFSET", "LAG"}
}

// Rows implements output.Tabler.
func (r groupViewResult) Rows() [][]string {
	rows := make([][]string, len(r.Lags))
	for i, l := range r.Lags {
		rows[i] = []string{
			l.Topic,
			strconv.FormatInt(int64(l.Partition), 10),
			strconv.FormatInt(l.CurrentOffset, 10),
			strconv.FormatInt(l.LogEndOffset, 10),
			strconv.FormatInt(l.Lag, 10),
		}
	}
	return rows
}
