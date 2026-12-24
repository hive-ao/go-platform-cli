// @author Seok Kyun. Choi.
// @since 2026-07-02
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/comment"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/commit"
	clicfg "github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/credential"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/discussion"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/file"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/group"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/instance"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/issue"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/label"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/milestone"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/mr"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/pipeline"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/project"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/release"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/search"
)

// Execute runs the root command and returns the process exit code. On
// error it prints the JSON error envelope (AI 에이전트 모드) or plain text,
// matching whichever agent-mode resolution the failed command itself would
// have used — see cliutil.ResolveAgentMode.
func Execute() int {
	agentMode := cliutil.ResolveAgentMode(os.Args[1:])

	err := newRootCmd().Execute()
	if err == nil {
		return 0
	}

	if agentMode {
		cliutil.PrintAgentError(os.Stderr, err)
	} else {
		fmt.Fprintln(os.Stderr, cliutil.FormatError(err))
	}

	return cliutil.ExitCode(err)
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "gitlab-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "GitLab 프로젝트·MR·댓글을 관리하는 CLI",
		Long: `gitlab-cli는 Self-hosted GitLab(REST API v4)을 대상으로 프로젝트 생성·수정,
Merge Request, 댓글을 터미널에서 관리하는 CLI다.

설정은 --config 플래그로 지정하거나 기본값 ~/.gitlab-cli/config.yaml을 사용하며,
CLI 플래그 > 환경변수(GITLAB_CLI_*) > config.yaml 순으로 병합된다.

--agent 플래그를 주면 확인 프롬프트 없이 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if debug, _ := cmd.Flags().GetBool("debug"); debug {
				cliutil.EnableHTTPDebug(cmd.ErrOrStderr())
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.gitlab-cli/config.yaml)")
	cmd.PersistentFlags().String("profile", "", "연결 프로필 이름 (기본값: GITLAB_CLI_PROFILE → default.profile → default)")
	cmd.PersistentFlags().String("host", "", "GitLab 호스트 URL (config 오버라이드)")
	cmd.PersistentFlags().String("token", "", "Personal Access Token (config 오버라이드)")
	cmd.PersistentFlags().String("project", "", "프로젝트 경로 (org/repo 형식)")
	cmd.PersistentFlags().Bool("json", false, "JSON 형식으로 출력")
	cmd.PersistentFlags().Bool("yaml", false, "YAML 형식으로 출력")
	cmd.PersistentFlags().Bool("no-color", false, "컬러 출력 비활성화")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (프롬프트 없음, JSON 출력)")
	cmd.PersistentFlags().Bool("debug", false, "HTTP 요청/응답 디버그 출력")

	cmd.AddCommand(clicfg.NewCommand())
	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(group.NewCommand())
	cmd.AddCommand(project.NewCommand())
	cmd.AddCommand(instance.NewCommand())
	cmd.AddCommand(mr.NewCommand())
	cmd.AddCommand(pipeline.NewCommand())
	cmd.AddCommand(issue.NewCommand())
	cmd.AddCommand(label.NewCommand())
	cmd.AddCommand(milestone.NewCommand())
	cmd.AddCommand(comment.NewCommand())
	cmd.AddCommand(commit.NewCommand())
	cmd.AddCommand(discussion.NewCommand())
	cmd.AddCommand(file.NewCommand())
	cmd.AddCommand(search.NewCommand())
	cmd.AddCommand(release.NewCommand())
	cmd.AddCommand(credential.NewCommand())

	return cmd
}
