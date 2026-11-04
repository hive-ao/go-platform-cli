// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

var (
	networkColumns = []column{{"NETWORK ID", "ID"}, {"NAME", "Name"}, {"DRIVER", "Driver"}, {"SCOPE", "Scope"}}
	volumeColumns  = []column{{"DRIVER", "Driver"}, {"VOLUME NAME", "Name"}}
)

func newNetworkCmd() *cobra.Command {
	return groupCmd("network", "네트워크",
		newLsCmd("network", networkColumns),
		newCreateCmd("network", "네트워크"),
		newResourceRmCmd("network", "네트워크", "네트워크가 사라져 붙어 있던 설정(서브넷·별칭)을 되살릴 수 없다"),
		newPruneCmd(pruneSpec{group: "network", what: "쓰지 않는 네트워크", reason: "네트워크와 그 설정이 사라진다"}),
	)
}

func newVolumeCmd() *cobra.Command {
	return groupCmd("volume", "볼륨",
		newLsCmd("volume", volumeColumns),
		newCreateCmd("volume", "볼륨"),
		newResourceRmCmd("volume", "볼륨", "볼륨 데이터가 사라진다"),
		newPruneCmd(pruneSpec{group: "volume", what: "쓰지 않는 볼륨", reason: "볼륨 데이터가 사라진다",
			all: "이름 있는 볼륨도 쓰지 않으면 지운다"}),
	)
}

func newLsCmd(group string, columns []column) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ls",
		Short: group + " 목록 (docker " + group + " ls)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := flagVals(nil, cmd, "filter")
			return do(cmd, call{op: group + " ls", sub: []string{group, "ls"}, opts: opts, structured: jsonFormat,
				kind: outLines, columns: columns})
		},
	}
	cmd.Flags().StringArray("filter", nil, "docker 필터 (여러 번)")
	return cmd
}

func newCreateCmd(group, label string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <이름>",
		Short: label + "를 만든다 (docker " + group + " create)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames(label+" 이름", args...); err != nil {
				return err
			}
			opts := flagVal(nil, cmd, "driver")
			opts = flagVals(opts, cmd, "label")
			return do(cmd, call{op: group + " create", sub: []string{group, "create"}, opts: opts, pos: args, kind: outText})
		},
	}
	cmd.Flags().StringP("driver", "d", "", "드라이버")
	cmd.Flags().StringArray("label", nil, "라벨 KEY=VALUE (여러 번)")
	return cmd
}

func newResourceRmCmd(group, label, reason string) *cobra.Command {
	op := group + " rm"
	cmd := &cobra.Command{
		Use:   "rm <이름>...",
		Short: label + "를 지운다 (기본으로 막힘 — 허용 목록 \"" + op + "\")",
		Long:  guardedLong(label+"를 지운다(docker "+op+"). "+reason+".", op),
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ok, err := guarded(cmd, reason, label+" "+strings.Join(args, ", ")+"를 지우시겠습니까?")
			if err != nil || !ok {
				return err
			}
			if err := checkNames(label+" 이름", args...); err != nil {
				return err
			}
			return do(cmd, call{op: op, sub: []string{group, "rm"}, pos: args, kind: outText})
		},
	}
	addYes(cmd)
	return cmd
}
