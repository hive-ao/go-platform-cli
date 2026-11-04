// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"github.com/spf13/cobra"
)

var composePsColumns = []column{{"NAME", "Name"}, {"IMAGE", "Image"}, {"SERVICE", "Service"},
	{"STATUS", "Status"}, {"PORTS", "Ports"}}

func newComposeCmd() *cobra.Command {
	cmd := groupCmd("compose", "docker compose 프로젝트",
		newComposePsCmd(), newComposeConfigCmd(), newComposeUpCmd(), newComposeDownCmd(), newComposeRmCmd())
	cmd.PersistentFlags().StringArrayP("file", "f", nil, "compose 파일 (여러 번)")
	cmd.PersistentFlags().String("project-directory", "", "프로젝트 디렉터리")
	cmd.PersistentFlags().StringP("project-name", "p", "", "프로젝트 이름")
	return cmd
}

// composeSub returns ["compose", <global flags>…, words…].
func composeSub(cmd *cobra.Command, words ...string) []string {
	sub := []string{"compose"}
	sub = flagVals(sub, cmd, "file")
	sub = flagVal(sub, cmd, "project-directory")
	sub = flagVal(sub, cmd, "project-name")
	return append(sub, words...)
}

func newComposePsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ps [서비스...]",
		Short: "compose 프로젝트 컨테이너 목록 (docker compose ps)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("서비스", args...); err != nil {
				return err
			}
			opts := flagBool(nil, cmd, "all")
			return do(cmd, call{op: "compose ps", sub: composeSub(cmd, "ps"), opts: opts,
				structured: []string{"--format", "json"}, pos: args, kind: outLines, columns: composePsColumns})
		},
	}
	cmd.Flags().BoolP("all", "a", false, "멈춘 컨테이너도 보인다")
	return cmd
}

func newComposeConfigCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "합쳐진 compose 설정 (docker compose config, 사람에게는 YAML)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return do(cmd, call{op: "compose config", sub: composeSub(cmd, "config"),
				structured: []string{"--format", "json"}, kind: outDoc})
		},
	}
}

func newComposeUpCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "up [서비스...]",
		Short: "compose 프로젝트를 띄운다 (docker compose up)",
		Long: `compose 프로젝트를 띄운다. --detach가 없으면 docker compose up처럼 끝날 때까지 붙어 있다.
에이전트는 --detach를 쓴다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNames("서비스", args...); err != nil {
				return err
			}
			opts := flagBool(nil, cmd, "detach")
			opts = flagBool(opts, cmd, "build")
			opts = flagBool(opts, cmd, "wait")
			return do(cmd, call{op: "compose up", sub: composeSub(cmd, "up"), opts: opts, pos: args, kind: outText})
		},
	}
	cmd.Flags().BoolP("detach", "d", false, "백그라운드로 띄운다")
	cmd.Flags().Bool("build", false, "띄우기 전에 이미지를 빌드한다")
	cmd.Flags().Bool("wait", false, "서비스가 running/healthy가 될 때까지 기다린다(--detach와 함께)")
	return cmd
}

func newComposeDownCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "down",
		Short: "compose 프로젝트를 내린다 (docker compose down, --volumes는 기본으로 막힘)",
		Long: `compose 프로젝트의 컨테이너·네트워크를 내린다(docker compose down). compose up으로 다시 띄울 수 있다.
--volumes(-v)는 볼륨 데이터를 지워 되돌릴 수 없어 기본으로 막혀 있다. 사람이
~/.config/hive-cli/allow.yaml의 docker-cli 목록에 "compose down --volumes"를 넣어야 열린다.
열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var opts []string
			if v, _ := cmd.Flags().GetBool("volumes"); v {
				ok, err := guarded(cmd, "볼륨 데이터가 사라진다", "compose 프로젝트를 내리고 볼륨까지 지우시겠습니까?", "volumes")
				if err != nil || !ok {
					return err
				}
				opts = append(opts, "--volumes")
			}
			return do(cmd, call{op: "compose down", sub: composeSub(cmd, "down"), opts: opts, kind: outText})
		},
	}
	cmd.Flags().BoolP("volumes", "v", false, "볼륨까지 지운다 (기본으로 막힘 — 허용 목록 \"compose down --volumes\")")
	addYes(cmd)
	return cmd
}

func newComposeRmCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rm [서비스...]",
		Short: "멈춘 compose 서비스 컨테이너를 지운다 (기본으로 막힘 — 허용 목록 \"compose rm\")",
		Long:  guardedLong("멈춘 compose 서비스 컨테이너를 지운다(docker compose rm). --stop이면 먼저 멈춘다.", "compose rm"),
		RunE: func(cmd *cobra.Command, args []string) error {
			ok, err := guarded(cmd, "컨테이너와 그 안에서 바뀐 파일이 사라진다", "compose 서비스 컨테이너를 지우시겠습니까?")
			if err != nil || !ok {
				return err
			}
			if err := checkNames("서비스", args...); err != nil {
				return err
			}
			opts := flagBool(nil, cmd, "stop")
			opts = append(opts, "--force")
			return do(cmd, call{op: "compose rm", sub: composeSub(cmd, "rm"), opts: opts, pos: args, kind: outText})
		},
	}
	cmd.Flags().BoolP("stop", "s", false, "지우기 전에 멈춘다")
	addYes(cmd)
	return cmd
}
