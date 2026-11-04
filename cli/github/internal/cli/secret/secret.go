// Package secret lists GitHub Actions secret names. Values are never readable
// through the API, and setting or deleting secrets is not offered here.
package secret

import (
	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// NewCommand returns the `secret` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret",
		Short: "GitHub Actions 시크릿 이름을 조회한다 (값은 API로 읽을 수 없다)",
	}
	cmd.AddCommand(newListCmd())
	return cmd
}

type secretResult struct {
	Name      string `json:"name" yaml:"name"`
	CreatedAt string `json:"created_at" yaml:"created_at"`
	UpdatedAt string `json:"updated_at" yaml:"updated_at"`
}

type secretListResult []secretResult

// Header implements output.Tabler.
func (l secretListResult) Header() []string { return []string{"NAME", "CREATED", "UPDATED"} }

// Rows implements output.Tabler.
func (l secretListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, s := range l {
		rows[i] = []string{s.Name, s.CreatedAt, s.UpdatedAt}
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "저장소(또는 --env 환경)의 Actions 시크릿 이름·만든 시각·바꾼 시각을 조회한다",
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
			envName, _ := cmd.Flags().GetString("env")
			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}
			var repoID int64
			if envName != "" {
				r, _, err := client.Repositories.Get(cmd.Context(), owner, name)
				if err != nil {
					return err
				}
				repoID = r.GetID()
			}
			opts := &github.ListOptions{PerPage: 100}
			out := secretListResult{}
			for {
				var s *github.Secrets
				var resp *github.Response
				if envName != "" {
					s, resp, err = client.Actions.ListEnvSecrets(cmd.Context(), int(repoID), envName, opts)
				} else {
					s, resp, err = client.Actions.ListRepoSecrets(cmd.Context(), owner, name, opts)
				}
				if err != nil {
					return err
				}
				for _, x := range s.Secrets {
					out = append(out, secretResult{
						Name:      x.Name,
						CreatedAt: x.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
						UpdatedAt: x.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
					})
				}
				if resp.NextPage == 0 {
					break
				}
				opts.Page = resp.NextPage
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, out, &cliutil.Meta{Total: len(out)})
		},
	}
	cmd.Flags().String("env", "", "환경(Environment) 시크릿을 조회할 환경 이름")
	return cmd
}
