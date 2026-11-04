// @author Seok Kyun. Choi.
// @since 2026-07-12
package repo

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

type repoDeleteResult struct {
	Repo    string `json:"repo" yaml:"repo"`
	Deleted bool   `json:"deleted" yaml:"deleted"`
}

func (r repoDeleteResult) String() string { return fmt.Sprintf("삭제함: %s", r.Repo) }

// newDeleteCmd deletes a repository. It is closed by default: a person must
// allow "repo delete" for github-cli in ~/.config/hive-cli/allow.yaml
// (pkg/guard). Then it still asks y/N unless --yes or --agent.
func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <owner/repo>",
		Short: "GitHub 저장소를 삭제한다 (기본으로 막힘 — 허용 목록에 있어야 함)",
		Long: `GitHub 저장소를 삭제한다. 저장소·이슈·PR·Actions·Release가 전부 사라지는 되돌릴 수 없는 작업이라
기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의 github-cli 목록에 "repo delete"를 넣어야 열린다.
열려도 확인 프롬프트가 있다(--yes·--agent면 생략). 토큰에 delete_repo 권한이 있어야 한다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "저장소·이슈·PR·Actions·Release가 전부 사라진다"); err != nil {
				return err
			}
			owner, name, err := cliutil.ParseOwnerRepo(args[0])
			if err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("저장소 %s/%s를 삭제하시겠습니까? (되돌릴 수 없습니다)", owner, name))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}
			if _, err := client.Repositories.Delete(cmd.Context(), owner, name); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, repoDeleteResult{Repo: owner + "/" + name, Deleted: true}, nil)
		},
	}
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")
	return cmd
}
