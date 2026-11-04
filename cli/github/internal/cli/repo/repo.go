// @author Seok Kyun. Choi.
// @since 2026-07-12
package repo

import (
	"context"
	"fmt"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// NewCommand returns the `repo` command with its list/view/create/update/
// archive/delete subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repo",
		Short: "GitHub 저장소를 조회·생성·수정·아카이브한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd(), newArchiveCmd(), newDeleteCmd())

	return cmd
}

// applyExtras applies the webhooks and branch protection rules configured
// under repo.webhooks/repo.protected_branches, run after both `repo create`
// and `repo update` so config drift is reconciled on every call.
func applyExtras(ctx context.Context, client *github.Client, owner, name string, cfg *config.Config) error {
	if len(cfg.Repo.Webhooks) > 0 {
		hooks := make([]api.WebhookInput, len(cfg.Repo.Webhooks))
		for i, h := range cfg.Repo.Webhooks {
			hooks[i] = api.WebhookInput{
				URL:         h.URL,
				SecretToken: h.Secret,
				ContentType: h.ContentType,
				Events:      h.Events,
				Active:      true,
			}
		}
		if err := api.ApplyWebhooks(ctx, client, owner, name, hooks); err != nil {
			return err
		}
	}

	if len(cfg.Repo.ProtectedBranches) > 0 {
		branches := make([]api.ProtectedBranchInput, len(cfg.Repo.ProtectedBranches))
		for i, pb := range cfg.Repo.ProtectedBranches {
			branches[i] = api.ProtectedBranchInput{
				Name:                   pb.Name,
				RequirePullRequest:     pb.RequirePullRequest,
				RequiredApprovingCount: pb.RequiredApprovingCount,
				EnforceAdmins:          pb.EnforceAdmins,
				AllowForcePushes:       pb.AllowForcePushes,
				AllowDeletions:         pb.AllowDeletions,
			}
		}
		if err := api.ApplyProtectedBranches(ctx, client, owner, name, branches); err != nil {
			return err
		}
	}

	if len(cfg.Repo.Secrets) > 0 {
		secrets := make([]api.SecretInput, len(cfg.Repo.Secrets))
		for i, s := range cfg.Repo.Secrets {
			secrets[i] = api.SecretInput{
				Name:  s.Name,
				Value: s.Value,
			}
		}
		if err := api.ApplySecrets(ctx, client, owner, name, secrets); err != nil {
			return err
		}
	}

	return nil
}

// repoResult is the human/JSON/YAML view of a single repository.
type repoResult struct {
	Name          string `json:"name" yaml:"name"`
	FullName      string `json:"full_name" yaml:"full_name"`
	URL           string `json:"url" yaml:"url"`
	Visibility    string `json:"visibility" yaml:"visibility"`
	DefaultBranch string `json:"default_branch" yaml:"default_branch"`
	Archived      bool   `json:"archived" yaml:"archived"`
}

// String renders repoResult for human-mode output (used via fmt's %v).
func (r repoResult) String() string {
	return fmt.Sprintf(
		"Name:           %s\nFull Name:      %s\nURL:            %s\nVisibility:     %s\nDefault Branch: %s\nArchived:       %t",
		r.Name, r.FullName, r.URL, r.Visibility, r.DefaultBranch, r.Archived,
	)
}

func newRepoResult(r *github.Repository) repoResult {
	return repoResult{
		Name:          r.GetName(),
		FullName:      r.GetFullName(),
		URL:           r.GetHTMLURL(),
		Visibility:    visibilityOf(r),
		DefaultBranch: r.GetDefaultBranch(),
		Archived:      r.GetArchived(),
	}
}

func visibilityOf(r *github.Repository) string {
	if r.GetPrivate() {
		return "private"
	}
	return "public"
}

// repoListResult is the human/JSON/YAML view of a repository list; it
// implements output.Tabler for human-mode table rendering.
type repoListResult []repoResult

func newRepoListResult(repos []*github.Repository) repoListResult {
	results := make(repoListResult, len(repos))
	for i, r := range repos {
		results[i] = newRepoResult(r)
	}
	return results
}

// Header implements output.Tabler.
func (l repoListResult) Header() []string {
	return []string{"NAME", "FULL_NAME", "VISIBILITY", "URL"}
}

// Rows implements output.Tabler.
func (l repoListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, r.FullName, r.Visibility, r.URL}
	}
	return rows
}
