// @author Seok Kyun. Choi.
// @since 2026-07-13
package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/syaku/go-git-cli/internal/config"
	"github.com/syaku/go-git-cli/internal/discover"
	"github.com/syaku/go-git-cli/internal/runner"
)

// Execute runs the root command and returns the process exit code.
func Execute() int {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "git-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "여러 git 저장소에 동일한 git 명령을 일괄 실행하는 CLI",
		Long: `git-cli는 --baseDir 하위에서 .git 저장소를 자동으로 찾아, 입력받은
git 명령을 그대로 각 저장소에 실행하는 pass-through 도구다.

  git-cli pull
  git-cli --baseDir ~/workspace/frontend/* status

아직 로컬에 없는 저장소를 만드는 clone은 자동 탐색이 불가능하므로
별도 설정 파일(기본값: ~/.git-cli/config.yaml)을 사용한다.`,
		// clone 외의 모든 git 명령(pull, status, log --oneline 등)은
		// 서브커맨드로 등록하지 않고 pass-through로 그대로 전달한다.
		// pflag의 기본 파싱은 인자 순서에 상관없이 모든 "-"로 시작하는
		// 토큰을 git-cli 자신의 플래그로 해석하려 들기 때문에(git의
		// --oneline 같은 플래그까지 가로챔), DisableFlagParsing으로 끄고
		// 맨 앞의 --baseDir만 직접 파싱한 뒤 나머지는 그대로 넘긴다.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
				return cmd.Help()
			}

			baseDir, rest, err := splitBaseDir(args)
			if err != nil {
				return err
			}
			if len(rest) == 0 {
				return cmd.Help()
			}

			if err := runner.EnsureGitAvailable(); err != nil {
				return err
			}

			repos, err := discover.Find(baseDir)
			if err != nil {
				return err
			}

			cfgPath, err := config.DefaultPath()
			if err != nil {
				return err
			}
			protectedBranches, err := config.LoadProtectedBranches(cfgPath)
			if err != nil {
				return err
			}

			if !runner.RunAll(repos, rest, protectedBranches) {
				return fmt.Errorf("일부 저장소에서 명령이 실패했습니다")
			}
			return nil
		},
	}

	// 문서화 목적으로 등록한다(도움말 출력용). 실제 값은 DisableFlagParsing
	// 때문에 pflag가 아니라 splitBaseDir()이 직접 파싱한다.
	cmd.PersistentFlags().String("baseDir", ".", "git 저장소를 찾을 기준 경로 (절대/상대/glob 가능)")
	cmd.PersistentFlags().String("config", "", "clone에 사용할 설정 파일 경로 (기본값: ~/.git-cli/config.yaml)")
	cmd.PersistentFlags().StringP("group", "g", "", "clone 시 특정 그룹만 실행 (groups[].name 기준)")

	cmd.AddCommand(newCloneCmd())

	return cmd
}

// splitBaseDir consumes a leading --baseDir(=value) flag from args and
// returns its value along with the remaining args untouched. If no
// --baseDir flag is present, baseDir defaults to ".".
func splitBaseDir(args []string) (baseDir string, rest []string, err error) {
	baseDir = "."
	if len(args) == 0 {
		return baseDir, nil, nil
	}

	switch {
	case args[0] == "--baseDir":
		if len(args) < 2 {
			return "", nil, fmt.Errorf("--baseDir 값이 없습니다")
		}
		return args[1], args[2:], nil
	case strings.HasPrefix(args[0], "--baseDir="):
		return strings.TrimPrefix(args[0], "--baseDir="), args[1:], nil
	default:
		return baseDir, args, nil
	}
}
