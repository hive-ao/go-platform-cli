// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// guardedCommands are irreversible commands at the root. Each is closed
// unless a person allowed its command path for docker-cli in
// ~/.config/hive-cli/allow.yaml (pkg/guard); then it still asks y/N unless
// --yes or --agent.
func guardedCommands() []*cobra.Command {
	return []*cobra.Command{newRmCmd(), newRmiCmd(), newKillCmd(), newPushCmd()}
}

const allowHint = "기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의 docker-cli 목록에 %q를 넣어야 열린다.\n열려도 확인 프롬프트가 있다(--yes·--agent면 생략)."

func guardedLong(what, op string) string {
	return what + "\n" + fmt.Sprintf(allowHint, op)
}

func newRmCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rm <컨테이너>...",
		Short: "컨테이너를 지운다 (기본으로 막힘 — 허용 목록 \"rm\")",
		Long:  guardedLong("컨테이너를 지운다(docker rm). 컨테이너의 쓰기 계층이 사라진다. --force도 같은 명령 경로 \"rm\"이다.", "rm"),
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ok, err := guarded(cmd, "컨테이너와 그 안에서 바뀐 파일이 사라진다", "컨테이너 "+strings.Join(args, ", ")+"를 지우시겠습니까?")
			if err != nil || !ok {
				return err
			}
			if err := checkNames("컨테이너", args...); err != nil {
				return err
			}
			opts := flagBool(nil, cmd, "force")
			return do(cmd, call{op: "rm", sub: []string{"rm"}, opts: opts, pos: args, kind: outText})
		},
	}
	cmd.Flags().BoolP("force", "f", false, "실행 중이어도 지운다")
	addYes(cmd)
	return cmd
}

func newRmiCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rmi <이미지>...",
		Short: "이미지를 지운다 (기본으로 막힘 — 허용 목록 \"rmi\")",
		Long:  guardedLong("이미지를 지운다(docker rmi). 레지스트리에 없는 로컬 빌드 이미지는 되살릴 수 없다.", "rmi"),
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ok, err := guarded(cmd, "레지스트리에 없는 로컬 이미지는 되살릴 수 없다", "이미지 "+strings.Join(args, ", ")+"를 지우시겠습니까?")
			if err != nil || !ok {
				return err
			}
			if err := checkNames("이미지", args...); err != nil {
				return err
			}
			opts := flagBool(nil, cmd, "force")
			return do(cmd, call{op: "rmi", sub: []string{"rmi"}, opts: opts, pos: args, kind: outText})
		},
	}
	cmd.Flags().BoolP("force", "f", false, "쓰는 컨테이너가 있어도 지운다")
	addYes(cmd)
	return cmd
}

func newKillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "kill <컨테이너>...",
		Short: "컨테이너를 강제로 끝낸다 (기본으로 막힘 — 허용 목록 \"kill\")",
		Long:  guardedLong("컨테이너에 SIGKILL(또는 --signal)을 보낸다(docker kill). 정리 없이 끝나 처리 중인 작업·쓰던 데이터가 사라질 수 있다.", "kill"),
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ok, err := guarded(cmd, "정리 없이 끝나 처리 중인 작업·쓰던 데이터가 사라질 수 있다", "컨테이너 "+strings.Join(args, ", ")+"를 강제로 끝내시겠습니까?")
			if err != nil || !ok {
				return err
			}
			if err := checkNames("컨테이너", args...); err != nil {
				return err
			}
			opts := flagVal(nil, cmd, "signal")
			return do(cmd, call{op: "kill", sub: []string{"kill"}, opts: opts, pos: args, kind: outText})
		},
	}
	cmd.Flags().StringP("signal", "s", "", "보낼 시그널 (기본 KILL)")
	addYes(cmd)
	return cmd
}

func newPushCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "push <이미지[:태그]>",
		Short: "이미지를 레지스트리에 올린다 (기본으로 막힘 — 허용 목록 \"push\")",
		Long:  guardedLong("이미지를 레지스트리에 올린다(docker push). 같은 태그가 있으면 원격 태그를 덮어써 이전 이미지를 가리킬 수 없게 된다.", "push"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ok, err := guarded(cmd, "원격 태그를 덮어써 이전 이미지를 가리킬 수 없게 된다", "이미지 "+args[0]+"를 올리시겠습니까?")
			if err != nil || !ok {
				return err
			}
			if err := checkNames("이미지", args...); err != nil {
				return err
			}
			return do(cmd, call{op: "push", sub: []string{"push"}, structured: []string{"--quiet"}, pos: args, kind: outText})
		},
	}
	addYes(cmd)
	return cmd
}

// pruneSpec describes one `<group> prune`.
type pruneSpec struct {
	group  string // system, image, container, volume, network, builder
	what   string // what it removes, for help and prompt
	reason string
	all    string // help of --all, "" when the command has none
}

// newPruneCmd returns `<group> prune`, closed by default (op "<group> prune").
// docker's own prompt is skipped with --force after ours.
func newPruneCmd(s pruneSpec) *cobra.Command {
	op := s.group + " prune"
	cmd := &cobra.Command{
		Use:   "prune",
		Short: s.what + "을(를) 한꺼번에 지운다 (기본으로 막힘 — 허용 목록 \"" + op + "\")",
		Long:  guardedLong(s.what+"을(를) 한꺼번에 지운다(docker "+op+").", op),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ok, err := guarded(cmd, s.reason, s.what+"을(를) 지우시겠습니까?")
			if err != nil || !ok {
				return err
			}
			var opts []string
			if s.all != "" {
				opts = flagBool(opts, cmd, "all")
			}
			if s.group == "system" {
				opts = flagBool(opts, cmd, "volumes")
			}
			opts = flagVals(opts, cmd, "filter")
			opts = append(opts, "--force")
			return do(cmd, call{op: op, sub: []string{s.group, "prune"}, opts: opts, kind: outText})
		},
	}
	if s.all != "" {
		cmd.Flags().BoolP("all", "a", false, s.all)
	}
	if s.group == "system" {
		cmd.Flags().Bool("volumes", false, "쓰지 않는 볼륨도 지운다")
	}
	cmd.Flags().StringArray("filter", nil, "docker 필터 (예: until=24h; 여러 번)")
	addYes(cmd)
	return cmd
}

func groupCmd(name, short string, sub ...*cobra.Command) *cobra.Command {
	cmd := &cobra.Command{Use: name, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}
	cmd.AddCommand(sub...)
	return cmd
}

func newSystemCmd() *cobra.Command {
	return groupCmd("system", "docker 시스템 전체", newPruneCmd(pruneSpec{group: "system",
		what: "멈춘 컨테이너·쓰지 않는 네트워크·이미지·빌드 캐시", reason: "멈춘 컨테이너·이미지·빌드 캐시(--volumes면 볼륨 데이터)가 사라진다",
		all: "태그 있는 이미지도 쓰지 않으면 지운다"}))
}

func newImageCmd() *cobra.Command {
	return groupCmd("image", "이미지", newPruneCmd(pruneSpec{group: "image",
		what: "쓰지 않는 이미지", reason: "레지스트리에 없는 로컬 이미지는 되살릴 수 없다",
		all: "dangling뿐 아니라 쓰지 않는 이미지 전부"}))
}

func newContainerCmd() *cobra.Command {
	return groupCmd("container", "컨테이너", newPruneCmd(pruneSpec{group: "container",
		what: "멈춘 컨테이너", reason: "멈춘 컨테이너와 그 안에서 바뀐 파일이 사라진다"}))
}

func newBuilderCmd() *cobra.Command {
	return groupCmd("builder", "빌드 캐시", newPruneCmd(pruneSpec{group: "builder",
		what: "빌드 캐시", reason: "빌드 캐시가 사라진다", all: "dangling뿐 아니라 빌드 캐시 전부"}))
}
