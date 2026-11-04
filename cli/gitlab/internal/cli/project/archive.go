// @author Seok Kyun. Choi.
// @since 2026-10-20
package project

import (
	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newArchiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "archive <group/project>",
		Short: "GitLab 프로젝트를 아카이브(읽기 전용)한다 — unarchive로 되돌린다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runArchive(cmd, args[0], api.ArchiveProject)
		},
	}
}

func newUnarchiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unarchive <group/project>",
		Short: "아카이브된 GitLab 프로젝트를 다시 쓸 수 있게 되돌린다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runArchive(cmd, args[0], api.UnarchiveProject)
		},
	}
}

// runArchive calls fn (ArchiveProject or UnarchiveProject) and writes the
// updated project in the same shape as `project view`.
func runArchive(cmd *cobra.Command, projectPath string, fn func(*gitlab.Client, string) (*gitlab.Project, error)) error {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return err
	}

	client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
	if err != nil {
		return err
	}

	p, err := fn(client, projectPath)
	if err != nil {
		return err
	}

	return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newProjectResult(p), nil)
}
