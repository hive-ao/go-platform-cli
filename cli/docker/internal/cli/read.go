// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/docker/internal/cli/cliutil"
)

var (
	psColumns = []column{{"CONTAINER ID", "ID"}, {"IMAGE", "Image"}, {"STATUS", "Status"},
		{"PORTS", "Ports"}, {"NAMES", "Names"}}
	imagesColumns = []column{{"REPOSITORY", "Repository"}, {"TAG", "Tag"}, {"IMAGE ID", "ID"},
		{"CREATED", "CreatedSince"}, {"SIZE", "Size"}}
	statsColumns = []column{{"NAME", "Name"}, {"CPU %", "CPUPerc"}, {"MEM USAGE / LIMIT", "MemUsage"},
		{"MEM %", "MemPerc"}, {"NET I/O", "NetIO"}, {"BLOCK I/O", "BlockIO"}, {"PIDS", "PIDs"}}
	historyColumns = []column{{"IMAGE", "ID"}, {"CREATED", "CreatedSince"}, {"CREATED BY", "CreatedBy"},
		{"SIZE", "Size"}}
)

// readCommands are the commands that only look.
func readCommands() []*cobra.Command {
	return []*cobra.Command{
		newPsCmd(), newImagesCmd(), newInspectCmd(), newLogsCmd(), newStatsCmd(),
		newVersionCmd(), newInfoCmd(), newTopCmd(), newPortCmd(), newDiffCmd(), newHistoryCmd(),
	}
}

func newPsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ps",
		Short: "컨테이너 목록 (docker ps)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := flagBool(nil, cmd, "all")
			opts = flagVals(opts, cmd, "filter")
			return do(cmd, call{op: "ps", sub: []string{"ps"}, opts: opts, structured: jsonFormat,
				kind: outLines, columns: psColumns})
		},
	}
	cmd.Flags().BoolP("all", "a", false, "멈춘 컨테이너도 보인다")
	cmd.Flags().StringArray("filter", nil, "docker 필터 (예: status=running, name=web; 여러 번)")
	return cmd
}

func newImagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "images [저장소[:태그]]",
		Short: "이미지 목록 (docker images)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("저장소", args...); err != nil {
				return err
			}
			opts := flagBool(nil, cmd, "all")
			opts = flagVals(opts, cmd, "filter")
			return do(cmd, call{op: "images", sub: []string{"images"}, opts: opts, structured: jsonFormat,
				pos: args, kind: outLines, columns: imagesColumns})
		},
	}
	cmd.Flags().BoolP("all", "a", false, "중간 이미지도 보인다")
	cmd.Flags().StringArray("filter", nil, "docker 필터 (예: dangling=true; 여러 번)")
	return cmd
}

func newInspectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "inspect <이름|ID>...",
		Short: "컨테이너·이미지·볼륨·네트워크 상세 (docker inspect, JSON 배열)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("대상", args...); err != nil {
				return err
			}
			opts := flagVal(nil, cmd, "type")
			// docker inspect already prints a JSON array — no --format.
			return do(cmd, call{op: "inspect", sub: []string{"inspect"}, opts: opts, pos: args, kind: outDoc})
		},
	}
	cmd.Flags().String("type", "", "대상 종류로 좁힌다 (container·image·volume·network 등)")
	return cmd
}

func newLogsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logs <컨테이너>",
		Short: "컨테이너 로그 끝부분 (docker logs, follow 없음)",
		Long: `컨테이너 로그를 끝에서 --tail 줄만 가져온다(기본 200). 계속 따라가지(follow) 않는다.
--agent·--json이면 컨테이너 stdout·stderr를 나눠 {"stdout","stderr"}로 돌려준다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("컨테이너", args...); err != nil {
				return err
			}
			tail, _ := cmd.Flags().GetInt("tail")
			if tail < 0 {
				return cliutil.Usagef("--tail은 0 이상이어야 합니다")
			}
			opts := []string{"--tail=" + strconv.Itoa(tail)}
			opts = flagVal(opts, cmd, "since")
			opts = flagVal(opts, cmd, "until")
			opts = flagBool(opts, cmd, "timestamps")
			return do(cmd, call{op: "logs", sub: []string{"logs"}, opts: opts, pos: args, kind: outText})
		},
	}
	cmd.Flags().Int("tail", 200, "끝에서 가져올 줄 수")
	cmd.Flags().String("since", "", "이 시각 뒤 로그만 (예: 10m, 2026-11-04T10:00:00)")
	cmd.Flags().String("until", "", "이 시각 전 로그만")
	cmd.Flags().BoolP("timestamps", "t", false, "줄마다 시각을 붙인다")
	return cmd
}

func newStatsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stats [컨테이너...]",
		Short: "컨테이너 자원 사용량 한 번 (docker stats --no-stream)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("컨테이너", args...); err != nil {
				return err
			}
			return do(cmd, call{op: "stats", sub: []string{"stats"}, opts: []string{"--no-stream"},
				structured: jsonFormat, pos: args, kind: outLines, columns: statsColumns})
		},
	}
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "docker 클라이언트·서버 버전 (docker version)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return do(cmd, call{op: "version", sub: []string{"version"}, structured: jsonFormat, kind: outDoc})
		},
	}
}

func newInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "docker 시스템 정보 (docker info)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return do(cmd, call{op: "info", sub: []string{"info"}, structured: jsonFormat, kind: outDoc})
		},
	}
}

func newTopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "top <컨테이너>",
		Short: "컨테이너 안 프로세스 (docker top)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("컨테이너", args...); err != nil {
				return err
			}
			return do(cmd, call{op: "top", sub: []string{"top"}, pos: args, kind: outTop})
		},
	}
}

func newPortCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "port <컨테이너> [컨테이너 포트[/프로토콜]]",
		Short: "컨테이너 포트 매핑 (docker port)",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("인자", args...); err != nil {
				return err
			}
			return do(cmd, call{op: "port", sub: []string{"port"}, pos: args, kind: outPort})
		},
	}
}

func newDiffCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "diff <컨테이너>",
		Short: "컨테이너 파일 시스템 변경 (docker diff, A 추가·C 변경·D 삭제)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("컨테이너", args...); err != nil {
				return err
			}
			return do(cmd, call{op: "diff", sub: []string{"diff"}, pos: args, kind: outDiff})
		},
	}
}

func newHistoryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "history <이미지>",
		Short: "이미지 레이어 이력 (docker history)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("이미지", args...); err != nil {
				return err
			}
			return do(cmd, call{op: "history", sub: []string{"history"}, structured: jsonFormat,
				pos: args, kind: outLines, columns: historyColumns})
		},
	}
}
