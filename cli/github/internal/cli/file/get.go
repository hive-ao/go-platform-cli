// @author Seok Kyun. Choi.
// @since 2026-07-12
package file

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <file-path>",
		Short: "저장소 파일 전체 내용을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			ref, _ := cmd.Flags().GetString("ref")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			f, err := api.GetFileContent(cmd.Context(), client, owner, name, args[0], ref)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, fileResult{
				Path:    f.Path,
				Ref:     f.Ref,
				Content: f.Content,
			}, nil)
		},
	}

	cmd.Flags().String("ref", "", "브랜치명, 태그, 또는 커밋 SHA (기본값: 저장소 기본 브랜치)")

	return cmd
}
