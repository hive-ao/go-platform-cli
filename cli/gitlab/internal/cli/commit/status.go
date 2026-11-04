// @author Seok Kyun. Choi.
// @since 2026-07-26
package commit

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
)

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "커밋 상태(CI/외부 체크)를 조회·설정한다",
	}
	cmd.AddCommand(newStatusListCmd(), newStatusSetCmd())
	return cmd
}

type statusItem struct {
	Name        string `json:"name" yaml:"name"`
	Status      string `json:"status" yaml:"status"`
	Description string `json:"description" yaml:"description"`
	TargetURL   string `json:"target_url" yaml:"target_url"`
}

// String renders statusItem for human-mode output.
func (r statusItem) String() string {
	return fmt.Sprintf("Name: %s\nStatus: %s\nDescription: %s\nURL: %s", r.Name, r.Status, r.Description, r.TargetURL)
}

type statusListResult []statusItem

func newStatusListResult(statuses []*gitlab.CommitStatus) statusListResult {
	results := make(statusListResult, len(statuses))
	for i, s := range statuses {
		results[i] = statusItem{Name: s.Name, Status: s.Status, Description: s.Description, TargetURL: s.TargetURL}
	}
	return results
}

// Header implements output.Tabler.
func (l statusListResult) Header() []string { return []string{"NAME", "STATUS", "DESCRIPTION"} }

// Rows implements output.Tabler.
func (l statusListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, r.Status, r.Description}
	}
	return rows
}

func newStatusListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <sha>",
		Short: "커밋에 보고된 상태 목록을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			statuses, err := api.GetCommitStatuses(client, project, args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newStatusListResult(statuses), nil)
		},
	}
}

func newStatusSetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <sha>",
		Short: "커밋에 상태를 보고한다 (외부 CI/봇 연동용)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			state, _ := flags.GetString("state")
			ref, _ := flags.GetString("ref")
			name, _ := flags.GetString("name")
			context, _ := flags.GetString("context")
			targetURL, _ := flags.GetString("target-url")
			description, _ := flags.GetString("description")

			status, err := api.SetCommitStatus(client, project, args[0], api.SetCommitStatusInput{
				State:       state,
				Ref:         ref,
				Name:        name,
				Context:     context,
				TargetURL:   targetURL,
				Description: description,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, statusItem{
				Name: status.Name, Status: status.Status, Description: status.Description, TargetURL: status.TargetURL,
			}, nil)
		},
	}

	cmd.Flags().String("state", "", "pending|running|success|failed|canceled (필수)")
	cmd.Flags().String("ref", "", "브랜치/태그 (모호할 때 지정)")
	cmd.Flags().String("name", "", "상태 보고 이름 (기본값: default)")
	cmd.Flags().String("context", "", "name의 별칭")
	cmd.Flags().String("target-url", "", "상세 정보 링크")
	cmd.Flags().String("description", "", "상태 설명")

	_ = cmd.MarkFlagRequired("state")

	return cmd
}
