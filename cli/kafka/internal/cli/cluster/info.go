// @author Seok Kyun. Choi.
// @since 2026-08-23
package cluster

import (
	"context"
	"strconv"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/kafka"
	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/cliutil"
)

// brokerRow is the human/JSON/YAML view of a single broker.
type brokerRow struct {
	NodeID int32  `json:"node_id" yaml:"node_id"`
	Host   string `json:"host" yaml:"host"`
	Port   int32  `json:"port" yaml:"port"`
	Rack   string `json:"rack,omitempty" yaml:"rack,omitempty"`
}

// clusterInfoResult is the human/JSON/YAML view of `cluster info`. It
// implements output.Tabler for human-mode table rendering (one row per
// broker; cluster-wide fields are omitted from the table and available via
// --json/--yaml).
type clusterInfoResult struct {
	ClusterID  string      `json:"cluster_id,omitempty" yaml:"cluster_id,omitempty"`
	Controller int32       `json:"controller" yaml:"controller"`
	TopicCount int         `json:"topic_count" yaml:"topic_count"`
	Brokers    []brokerRow `json:"brokers" yaml:"brokers"`
}

func newClusterInfoResult(info *api.ClusterInfo) clusterInfoResult {
	brokers := make([]brokerRow, len(info.Brokers))
	for i, b := range info.Brokers {
		brokers[i] = brokerRow{NodeID: b.NodeID, Host: b.Host, Port: b.Port, Rack: b.Rack}
	}
	return clusterInfoResult{
		ClusterID:  info.ClusterID,
		Controller: info.Controller,
		TopicCount: info.TopicCount,
		Brokers:    brokers,
	}
}

// Header implements output.Tabler.
func (r clusterInfoResult) Header() []string {
	return []string{"NODE_ID", "HOST", "PORT", "RACK", "CONTROLLER"}
}

// Rows implements output.Tabler.
func (r clusterInfoResult) Rows() [][]string {
	rows := make([][]string, len(r.Brokers))
	for i, b := range r.Brokers {
		controller := ""
		if b.NodeID == r.Controller {
			controller = "*"
		}
		rows[i] = []string{strconv.FormatInt(int64(b.NodeID), 10), b.Host, strconv.FormatInt(int64(b.Port), 10), b.Rack, controller}
	}
	return rows
}

func newInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "브로커 목록·컨트롤러·토픽 수를 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			defer client.Close()

			info, err := client.ClusterInfo(context.Background())
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newClusterInfoResult(info), nil)
		},
	}
}
