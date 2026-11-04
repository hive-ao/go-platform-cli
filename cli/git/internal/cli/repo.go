// @author Seok Kyun. Choi.
// @since 2026-08-03
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/git/internal/registry"
)

// newRepoCmd groups the registry-management subcommands under "repo" —
// not top-level "add"/"remove"/"list" — because "add" collides with the
// real "git add" (staging), which pass-through relies on
// (git-cli add -A). Namespacing under "repo" keeps that collision-free.
func newRepoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repo",
		Short: "git-cli 실행 대상 저장소 등록 관리 (--path 미지정 시 기본 대상)",
	}
	cmd.AddCommand(newRepoAddCmd())
	cmd.AddCommand(newRepoRemoveCmd())
	cmd.AddCommand(newRepoListCmd())
	return cmd
}

func newRepoAddCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add <path>",
		Short: "경로(또는 glob) 하위 저장소를 찾아 레지스트리에 등록",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			regPath, err := registry.DefaultPath()
			if err != nil {
				return err
			}
			added, err := registry.Add(regPath, args[0])
			if err != nil {
				return err
			}
			if len(added) == 0 {
				fmt.Println("이미 모두 등록되어 있습니다.")
				return nil
			}
			for _, r := range added {
				fmt.Printf("등록됨: %s\n", r)
			}
			return nil
		},
	}
}

func newRepoRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <path>",
		Short: "레지스트리에서 저장소 제거",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			regPath, err := registry.DefaultPath()
			if err != nil {
				return err
			}
			removed, err := registry.Remove(regPath, args[0])
			if err != nil {
				return err
			}
			if !removed {
				return fmt.Errorf("등록되지 않은 경로입니다: %s", args[0])
			}
			fmt.Printf("제거됨: %s\n", args[0])
			return nil
		},
	}
}

func newRepoListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "등록된 저장소 목록 출력",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			regPath, err := registry.DefaultPath()
			if err != nil {
				return err
			}
			repos, err := registry.List(regPath)
			if err != nil {
				return err
			}
			if len(repos) == 0 {
				fmt.Println("등록된 저장소가 없습니다.")
				return nil
			}
			existing, missing := registry.FilterExisting(repos)
			for _, r := range existing {
				fmt.Println(r)
			}
			for _, m := range missing {
				fmt.Fprintf(os.Stderr, "경고: 저장소를 찾을 수 없습니다(등록은 유지됨): %s\n", m)
			}
			return nil
		},
	}
}
