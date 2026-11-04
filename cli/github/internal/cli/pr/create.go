// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Pull Request를 생성한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			title, _ := flags.GetString("title")
			head, _ := flags.GetString("head")
			base, _ := flags.GetString("base")
			body, _ := flags.GetString("body")
			draft, _ := flags.GetBool("draft")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			created, err := api.CreatePullRequest(cmd.Context(), client, api.CreatePullRequestInput{
				Owner: owner,
				Repo:  name,
				Title: title,
				Head:  head,
				Base:  base,
				Body:  body,
				Draft: draft,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newPRResult(created, owner+"/"+name, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("title", "t", "", "PR 제목 (필수)")
	cmd.Flags().String("head", "", "소스 브랜치 (필수)")
	cmd.Flags().String("base", "", "대상 브랜치 (필수)")
	cmd.Flags().StringP("body", "b", "", "PR 본문")
	cmd.Flags().Bool("draft", false, "Draft PR로 생성")

	_ = cmd.MarkFlagRequired("title")
	_ = cmd.MarkFlagRequired("head")
	_ = cmd.MarkFlagRequired("base")

	return cmd
}
