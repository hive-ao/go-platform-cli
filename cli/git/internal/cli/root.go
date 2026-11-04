// @author Seok Kyun. Choi.
// @since 2026-07-13
package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/git/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/git/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/git/internal/discover"
	"github.com/hive-ao/go-platform-cli/cli/git/internal/registry"
	"github.com/hive-ao/go-platform-cli/cli/git/internal/runner"
)

// Execute runs the root command and returns the process exit code. On
// error it prints the JSON error envelope (agent 모드) or plain text,
// depending on whether --agent appears anywhere on the command line —
// resolved once up front since DisableFlagParsing keeps Cobra from parsing
// it for the pass-through root command itself.
func Execute() int {
	agentMode := resolveAgentMode(os.Args[1:])

	if err := newRootCmd().Execute(); err != nil {
		if agentMode {
			cliutil.PrintAgentError(os.Stderr, err)
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		return 1
	}
	return 0
}

// resolveAgentMode reports whether --agent appears anywhere on the raw
// command line. It runs before Cobra dispatches, so detection is identical
// for the pass-through root command (DisableFlagParsing) and the clone
// subcommand (normal flag parsing).
func resolveAgentMode(args []string) bool {
	for _, a := range args {
		if a == "--agent" {
			return true
		}
	}
	return false
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "git-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "여러 git 저장소에 동일한 git 명령을 일괄 실행하는 CLI",
		Long: `git-cli는 등록된 저장소 목록(또는 --path로 지정한 경로) 하위에서
.git 저장소를 찾아, 입력받은 git 명령을 그대로 각 저장소에 실행하는
pass-through 도구다.

  git-cli pull                              # repo add로 등록한 저장소 전체 대상
  git-cli --path ~/workspace/frontend/* status  # 이번 실행만 이 경로로 한정

  git-cli repo add ~/workspace/frontend/*   # 저장소 등록 (glob 가능)
  git-cli repo list                         # 등록된 저장소 확인
  git-cli repo remove ~/workspace/frontend/project-a

아직 로컬에 없는 저장소를 만드는 clone은 자동 탐색이 불가능하므로
별도 설정 파일(기본값: ~/.git-cli/config.yaml)을 사용한다.

--agent 플래그를 주면 확인 프롬프트 없이 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		// clone/repo 외의 모든 git 명령(pull, status, log --oneline 등)은
		// 서브커맨드로 등록하지 않고 pass-through로 그대로 전달한다.
		// pflag의 기본 파싱은 인자 순서에 상관없이 모든 "-"로 시작하는
		// 토큰을 git-cli 자신의 플래그로 해석하려 들기 때문에(git의
		// --oneline 같은 플래그까지 가로챔), DisableFlagParsing으로 끄고
		// 맨 앞의 --path만 직접 파싱한 뒤 나머지는 그대로 넘긴다.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
				return cmd.Help()
			}

			path, hasPath, rest, err := splitPathFlag(args)
			if err != nil {
				return err
			}
			agent, rest := splitAgentFlags(rest)
			if len(rest) == 0 {
				return cmd.Help()
			}

			// 되돌릴 수 없는 git 작업은 모든 브랜치에서 기본으로 막는다 — 허용 목록(pkg/guard)에 있어야 열린다.
			// 보호 브랜치 거부(runner)는 그 위에 그대로 남는다.
			if op, reason := runner.IrreversibleOp(rest); op != "" {
				if err := guard.Check("git-cli", op, reason); err != nil {
					return err
				}
			}

			if err := runner.EnsureGitAvailable(); err != nil {
				return err
			}

			repos, err := resolveTargets(path, hasPath)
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

			if agent {
				results := runner.RunAllAgent(repos, rest, protectedBranches)
				return cliutil.WriteAgentSuccess(os.Stdout, results, &cliutil.Meta{Total: len(results)})
			}

			if !runner.RunAll(repos, rest, protectedBranches) {
				return fmt.Errorf("일부 저장소에서 명령이 실패했습니다")
			}
			return nil
		},
	}

	// 문서화 목적으로 등록한다(도움말 출력용). 실제 값은 DisableFlagParsing
	// 때문에 pflag가 아니라 splitPathFlag()/splitAgentFlags()가 직접 파싱한다.
	cmd.PersistentFlags().String("path", "", "이번 실행 대상 경로 (절대/상대/glob, 생략 시 repo add로 등록된 저장소 전체)")
	cmd.PersistentFlags().String("config", "", "clone에 사용할 설정 파일 경로 (기본값: ~/.git-cli/config.yaml)")
	cmd.PersistentFlags().StringP("group", "g", "", "clone 시 특정 그룹만 실행 (groups[].name 기준)")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (프롬프트 없음, JSON 출력)")
	cmd.PersistentFlags().Bool("json", false, "--agent와 함께 전달됨 (에이전트 모드는 항상 JSON 출력이라 별도 동작 없음)")

	cmd.AddCommand(newCloneCmd())
	cmd.AddCommand(newRepoCmd())

	return cmd
}

// splitPathFlag consumes a leading --path(=value) flag from args and
// returns its value along with the remaining args untouched. hasPath
// reports whether --path was actually given — unlike the old --baseDir
// (which defaulted to "."), the absence of --path now means "use the
// registry" (see resolveTargets), so the no-flag case must be
// distinguishable from an explicit path.
func splitPathFlag(args []string) (path string, hasPath bool, rest []string, err error) {
	if len(args) == 0 {
		return "", false, nil, nil
	}

	switch {
	case args[0] == "--path":
		if len(args) < 2 {
			return "", false, nil, fmt.Errorf("--path 값이 없습니다")
		}
		return args[1], true, args[2:], nil
	case strings.HasPrefix(args[0], "--path="):
		return strings.TrimPrefix(args[0], "--path="), true, args[1:], nil
	default:
		return "", false, args, nil
	}
}

// resolveTargets decides which repositories a pass-through command runs
// against. An explicit --path always wins and behaves exactly like the
// old --baseDir (glob-aware, one-level auto discovery). Without --path,
// the target is the registry (git-cli repo add/remove/list) — repos that
// no longer look like git repositories on disk are dropped with a
// warning instead of failing the whole command.
func resolveTargets(path string, hasPath bool) ([]string, error) {
	if hasPath {
		return discover.Find(path)
	}

	regPath, err := registry.DefaultPath()
	if err != nil {
		return nil, err
	}
	all, err := registry.List(regPath)
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("등록된 저장소가 없습니다: git-cli repo add <path>로 등록하거나 --path로 실행 대상을 지정하세요")
	}

	existing, missing := registry.FilterExisting(all)
	for _, m := range missing {
		fmt.Fprintf(os.Stderr, "경고: 등록된 저장소를 찾을 수 없어 건너뜁니다: %s\n", m)
	}
	if len(existing) == 0 {
		return nil, fmt.Errorf("등록된 저장소를 모두 찾을 수 없습니다: git-cli repo list로 확인하세요")
	}
	return existing, nil
}

// splitAgentFlags removes --agent/--json tokens from args wherever they
// appear and reports whether agent mode is active. pkg/climcp.Run always
// appends "--agent" "--json" after the caller's own args, but a user might
// also type --agent up front (git-cli --agent status), so the whole slice
// is scanned rather than just the tail. Neither flag exists as a top-level
// git flag today, so removing them carries no collision risk with the
// actual git invocation.
func splitAgentFlags(args []string) (agent bool, rest []string) {
	rest = make([]string, 0, len(args))
	for _, a := range args {
		switch a {
		case "--agent":
			agent = true
		case "--json":
			// agent mode always implies JSON output; nothing further to do.
		default:
			rest = append(rest, a)
		}
	}
	return agent, rest
}
