// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// NewCommand returns the `project` command with its list/view/create/
// update/archive/unarchive/delete/ci/trigger/variable/protected-tag
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "GitLab 프로젝트를 조회·생성·수정·아카이브한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd(), newArchiveCmd(), newUnarchiveCmd(), newDeleteCmd(), newCICmd(), newTriggerCmd(), newVariableCmd(), newProtectedTagCmd())

	return cmd
}

// registerCommonFlags registers the flags shared by `project create` and
// `project update` — GitLab Project API(EditProject)-level settings.
func registerCommonFlags(cmd *cobra.Command) {
	cmd.Flags().String("visibility", "", "private | internal | public")
	cmd.Flags().String("default-branch", "", "기본 브랜치명")
	cmd.Flags().Bool("wiki", false, "위키 활성화")
	cmd.Flags().Bool("issues", false, "이슈 활성화")
	cmd.Flags().Bool("merge-requests", false, "MR 활성화")
	cmd.Flags().Bool("remove-source-branch-after-merge", false, "병합 후 소스 브랜치 삭제")
	cmd.Flags().String("merge-method", "", "merge | rebase_merge | ff")
	cmd.Flags().Int("approvals-before-merge", 0, "MR 병합 전 최소 승인 수")
	cmd.Flags().Bool("pipeline-required", false, "파이프라인 성공 시에만 병합 허용")
	cmd.Flags().Bool("discussions-resolved-required", false, "모든 토론 해결 시에만 병합 허용")
}

// projectResult is the human/JSON/YAML view of a created or updated project.
type projectResult struct {
	Name          string `json:"name" yaml:"name"`
	Path          string `json:"path" yaml:"path"`
	URL           string `json:"url" yaml:"url"`
	Visibility    string `json:"visibility" yaml:"visibility"`
	DefaultBranch string `json:"default_branch" yaml:"default_branch"`
	Archived      bool   `json:"archived" yaml:"archived"`
}

// String renders projectResult for human-mode output (used via fmt's %v).
func (r projectResult) String() string {
	return fmt.Sprintf(
		"Name:           %s\nPath:           %s\nURL:            %s\nVisibility:     %s\nDefault Branch: %s\nArchived:       %t",
		r.Name, r.Path, r.URL, r.Visibility, r.DefaultBranch, r.Archived,
	)
}

func newProjectResult(p *gitlab.Project) projectResult {
	return projectResult{
		Name:          p.Name,
		Path:          p.PathWithNamespace,
		URL:           p.WebURL,
		Visibility:    string(p.Visibility),
		DefaultBranch: p.DefaultBranch,
		Archived:      p.Archived,
	}
}

// projectListResult is the human/JSON/YAML view of a project list; it
// implements output.Tabler for human-mode table rendering.
type projectListResult []projectResult

func newProjectListResult(projects []*gitlab.Project) projectListResult {
	results := make(projectListResult, len(projects))
	for i, p := range projects {
		results[i] = newProjectResult(p)
	}
	return results
}

// Header implements output.Tabler.
func (l projectListResult) Header() []string {
	return []string{"NAME", "PATH", "VISIBILITY", "URL"}
}

// Rows implements output.Tabler.
func (l projectListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, r.Path, r.Visibility, r.URL}
	}
	return rows
}

// applyExtras applies branch protection rules and webhooks configured under
// project.protected_branches/project.webhooks, run after both `project
// create` and `project update` so config drift is reconciled on every call.
func applyExtras(client *gitlab.Client, projectID int, cfg *config.Config) error {
	if len(cfg.Project.ProtectedBranches) > 0 {
		branches := make([]api.ProtectedBranchInput, len(cfg.Project.ProtectedBranches))
		for i, pb := range cfg.Project.ProtectedBranches {
			branches[i] = api.ProtectedBranchInput{
				Name:           pb.Name,
				Push:           pb.Push,
				Merge:          pb.Merge,
				AllowForcePush: pb.AllowForcePush,
			}
		}
		if err := api.ApplyProtectedBranches(client, projectID, branches, api.ApplyModeConverge); err != nil {
			return err
		}
	}

	if len(cfg.Project.Webhooks) > 0 {
		hooks := make([]api.WebhookInput, len(cfg.Project.Webhooks))
		for i, h := range cfg.Project.Webhooks {
			hooks[i] = api.WebhookInput{
				URL:                    h.URL,
				SecretToken:            h.SecretToken,
				SSLVerify:              h.SSLVerify,
				PushEventsBranchFilter: h.PushEventsBranchFilter,
				Events: api.WebhookEventsInput{
					Push:                  h.Events.Push,
					TagPush:               h.Events.TagPush,
					Comments:              h.Events.Comments,
					ConfidentialComments:  h.Events.ConfidentialComments,
					WorkItems:             h.Events.WorkItems,
					ConfidentialWorkItems: h.Events.ConfidentialWorkItems,
					MergeRequests:         h.Events.MergeRequests,
					Job:                   h.Events.Job,
					Pipeline:              h.Events.Pipeline,
					WikiPage:              h.Events.WikiPage,
					Deployment:            h.Events.Deployment,
					Releases:              h.Events.Releases,
					ResourceAccessToken:   h.Events.ResourceAccessToken,
				},
			}
		}
		if err := api.ApplyWebhooks(client, projectID, hooks, api.ApplyModeSkipExisting); err != nil {
			return err
		}
	}

	if len(cfg.Project.Variables) > 0 {
		vars := make([]api.VariableInput, len(cfg.Project.Variables))
		for i, v := range cfg.Project.Variables {
			vars[i] = api.VariableInput{
				Key:          v.Key,
				Value:        v.Value,
				Protected:    v.Protected,
				Masked:       v.Masked,
				VariableType: v.VariableType,
			}
		}
		if err := api.ApplyVariables(client, projectID, vars); err != nil {
			return err
		}
	}

	return nil
}
