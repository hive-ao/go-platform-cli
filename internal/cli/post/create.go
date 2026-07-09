// @author Seok Kyun. Choi.
// @since 2026-07-03
package post

import (
	"github.com/spf13/cobra"

	"github.com/syaku/go-dooray-cli/internal/cli/cliutil"
	"github.com/syaku/go-dooray-cli/internal/config"
	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray"
	"github.com/syaku/go-dooray-cli/internal/mdparse"
	"github.com/syaku/go-dooray-cli/internal/registry"
)

// createResult is the human/JSON/YAML view of a created post.
type createResult struct {
	PostID string `json:"postId" yaml:"postId"`
	URL    string `json:"url,omitempty" yaml:"url,omitempty"`
}

// String renders createResult for human-mode output.
func (r createResult) String() string {
	if r.URL != "" {
		return r.PostID + "\n" + r.URL
	}
	return r.PostID
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <md-file>",
		Short: "두레이 업무를 등록한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}

			mdFile := args[0]
			subject, body, err := mdparse.Parse(mdFile)
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			postID, err := client.CreatePost(info.ID, subject, body)
			if err != nil {
				return err
			}

			regPath, err := cliutil.RegistryPath(cmd.Flags(), cfg)
			if err != nil {
				return err
			}
			reg, err := registry.Load(regPath)
			if err != nil {
				return err
			}
			reg.SetTask(project, mdFile, postID)
			if err := reg.Save(regPath); err != nil {
				return err
			}

			result := createResult{PostID: postID}
			if cfg.Dooray.Web != "" {
				result.URL = cfg.Dooray.Web + "/task/" + postID
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
