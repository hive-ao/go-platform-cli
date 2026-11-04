// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/docker/internal/cli/cliutil"
)

// writeCommands change state but can be undone (or redone): start/stop,
// pull, build, run, exec, tag, cp.
func writeCommands() []*cobra.Command {
	return []*cobra.Command{
		newLifecycleCmd("start", "멈춘 컨테이너를 시작한다 (docker start)"),
		newLifecycleCmd("stop", "컨테이너를 멈춘다 (docker stop)"),
		newLifecycleCmd("restart", "컨테이너를 다시 시작한다 (docker restart)"),
		newPullCmd(), newBuildCmd(), newRunCmd(), newExecCmd(), newTagCmd(), newCpCmd(),
	}
}

func newLifecycleCmd(name, short string) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <컨테이너>...",
		Short: short,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("컨테이너", args...); err != nil {
				return err
			}
			return do(cmd, call{op: name, sub: []string{name}, pos: args, kind: outText})
		},
	}
}

func newPullCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pull <이미지[:태그|@digest]>",
		Short: "이미지를 받는다 (docker pull, --agent·--json이면 --quiet)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("이미지", args...); err != nil {
				return err
			}
			opts := flagVal(nil, cmd, "platform")
			return do(cmd, call{op: "pull", sub: []string{"pull"}, opts: opts, structured: []string{"--quiet"},
				pos: args, kind: outText})
		},
	}
	cmd.Flags().String("platform", "", "플랫폼 (예: linux/amd64)")
	return cmd
}

func newBuildCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "build <컨텍스트 경로>",
		Short: "이미지를 빌드한다 (docker build, --agent·--json이면 --quiet로 이미지 ID만)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("컨텍스트 경로", args...); err != nil {
				return err
			}
			opts := flagVals(nil, cmd, "tag")
			opts = flagVal(opts, cmd, "file")
			opts = flagVals(opts, cmd, "build-arg")
			opts = flagVal(opts, cmd, "target")
			opts = flagVal(opts, cmd, "platform")
			opts = flagBool(opts, cmd, "no-cache")
			opts = flagBool(opts, cmd, "pull")
			return do(cmd, call{op: "build", sub: []string{"build"}, opts: opts, structured: []string{"--quiet"},
				pos: args, kind: outText})
		},
	}
	cmd.Flags().StringArrayP("tag", "t", nil, "이미지 이름:태그 (여러 번)")
	cmd.Flags().StringP("file", "f", "", "Dockerfile 경로")
	cmd.Flags().StringArray("build-arg", nil, "빌드 인자 KEY=VALUE (여러 번)")
	cmd.Flags().String("target", "", "빌드할 단계(stage)")
	cmd.Flags().String("platform", "", "플랫폼 (예: linux/amd64)")
	cmd.Flags().Bool("no-cache", false, "캐시를 쓰지 않는다")
	cmd.Flags().Bool("pull", false, "베이스 이미지를 늘 새로 받는다")
	return cmd
}

func newRunCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <이미지> [-- <명령>...]",
		Short: "새 컨테이너를 실행한다 (docker run, TTY·stdin 없음)",
		Long: `새 컨테이너를 실행한다. TTY·stdin을 붙이지 않는다(-i·-t 없음).
컨테이너 명령은 -- 뒤에 준다: docker-cli run --rm alpine -- echo hi
--detach가 없으면 컨테이너가 끝날 때까지 기다린다.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			image, command, _ := splitDash(cmd, args)
			if len(image) != 1 {
				return cliutil.Usagef("이미지 하나를 주고 컨테이너 명령은 -- 뒤에 주세요 (예: run alpine -- echo hi)")
			}
			if err := checkNames("이미지", image...); err != nil {
				return err
			}
			opts := flagBool(nil, cmd, "detach")
			opts = flagVal(opts, cmd, "name")
			opts = flagBool(opts, cmd, "rm")
			opts = flagVals(opts, cmd, "publish")
			opts = flagVals(opts, cmd, "env")
			opts = flagVals(opts, cmd, "volume")
			opts = flagVal(opts, cmd, "network")
			opts = flagVal(opts, cmd, "workdir")
			opts = flagVal(opts, cmd, "platform")
			// After the image docker stops reading its own flags, so the
			// command goes there as is.
			pos := append(append([]string{}, image...), command...)
			return do(cmd, call{op: "run", sub: []string{"run"}, opts: opts, pos: pos, kind: outText})
		},
	}
	cmd.Flags().BoolP("detach", "d", false, "백그라운드로 실행하고 컨테이너 ID를 돌려준다")
	cmd.Flags().String("name", "", "컨테이너 이름")
	cmd.Flags().Bool("rm", false, "끝나면 컨테이너를 지운다")
	cmd.Flags().StringArrayP("publish", "p", nil, "포트 매핑 호스트:컨테이너 (여러 번)")
	cmd.Flags().StringArrayP("env", "e", nil, "환경변수 KEY=VALUE (여러 번)")
	cmd.Flags().StringArrayP("volume", "v", nil, "볼륨·바인드 마운트 원본:대상[:옵션] (여러 번)")
	cmd.Flags().String("network", "", "붙일 네트워크")
	cmd.Flags().StringP("workdir", "w", "", "컨테이너 안 작업 디렉터리")
	cmd.Flags().String("platform", "", "플랫폼 (예: linux/amd64)")
	return cmd
}

func newExecCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "exec <컨테이너> -- <명령>...",
		Short: "실행 중인 컨테이너에서 명령을 실행한다 (docker exec, TTY·stdin 없음)",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			container, command, dash := splitDash(cmd, args)
			if !dash || len(container) != 1 || len(command) == 0 {
				return cliutil.Usagef("컨테이너 하나와 -- 뒤의 명령을 주세요 (예: exec web -- ls /app)")
			}
			if err := checkNames("컨테이너", container...); err != nil {
				return err
			}
			opts := flagVals(nil, cmd, "env")
			opts = flagVal(opts, cmd, "workdir")
			opts = flagVal(opts, cmd, "user")
			pos := append(append([]string{}, container...), command...)
			return do(cmd, call{op: "exec", sub: []string{"exec"}, opts: opts, pos: pos, kind: outText})
		},
	}
	cmd.Flags().StringArrayP("env", "e", nil, "환경변수 KEY=VALUE (여러 번)")
	cmd.Flags().StringP("workdir", "w", "", "컨테이너 안 작업 디렉터리")
	cmd.Flags().StringP("user", "u", "", "실행 사용자")
	return cmd
}

func newTagCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tag <원본 이미지> <새 이름[:태그]>",
		Short: "이미지에 이름을 더 붙인다 (docker tag)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("이미지", args...); err != nil {
				return err
			}
			return do(cmd, call{op: "tag", sub: []string{"tag"}, pos: args, kind: outText})
		},
	}
}

func newCpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "cp <원본> <대상>",
		Short: "컨테이너와 호스트 사이에 파일을 복사한다 (docker cp, 한쪽은 컨테이너:경로)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("경로", args...); err != nil {
				return err
			}
			return do(cmd, call{op: "cp", sub: []string{"cp"}, pos: args, kind: outText})
		},
	}
}
