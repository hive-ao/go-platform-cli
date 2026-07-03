// @author Seok Kyun. Choi.
// @since 2026-07-03
package post

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/syaku/go-dooray-cli/internal/cli/cliutil"
	"github.com/syaku/go-dooray-cli/internal/config"
	"github.com/syaku/go-dooray-cli/internal/dooray"
	"github.com/syaku/go-dooray-cli/internal/mdparse"
	"github.com/syaku/go-dooray-cli/internal/registry"
)

// updateResult is the human/JSON/YAML view of an updated post.
type updateResult struct {
	TaskNumber string `json:"taskNumber" yaml:"taskNumber"`
	URL        string `json:"url,omitempty" yaml:"url,omitempty"`
}

// String renders updateResult for human-mode output.
func (r updateResult) String() string {
	if r.URL != "" {
		return r.TaskNumber + "\n" + r.URL
	}
	return r.TaskNumber
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <md-file>",
		Short: "두레이 업무를 수정한다",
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
			id, _ := cmd.Flags().GetString("id")

			regPath, err := cliutil.RegistryPath(cmd.Flags(), cfg)
			if err != nil {
				return err
			}
			reg, err := registry.Load(regPath)
			if err != nil {
				return err
			}

			if id == "" {
				entry := reg.FindTask(project, mdFile)
				if entry == nil {
					return fmt.Errorf("--id 플래그가 없고 %s 에 등록 정보가 없습니다", regPath)
				}
				id = entry.PostID
			}

			subject, body, err := mdparse.Parse(mdFile)
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}
			projectID := info.ID

			var postID, taskNumber string
			if len(id) >= 15 {
				postID = id
				taskNumber = project + "/" + id
			} else {
				p, err := client.FetchPostByNumber(projectID, id)
				if err != nil {
					return err
				}
				postID = p.ID
				taskNumber = p.TaskNumber
			}

			if err := client.UpdatePost(projectID, postID, subject, body); err != nil {
				return err
			}

			result := updateResult{TaskNumber: taskNumber}
			if cfg.Dooray.Web != "" {
				result.URL = cfg.Dooray.Web + "/task/" + postID
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("id", "", "업무 번호 또는 post ID (생략 시 레지스트리에서 자동 조회)")

	return cmd
}
