// @author Seok Kyun. Choi.
// @since 2026-10-24
package actions

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

const (
	allowedAll       = "all"
	allowedLocalOnly = "local_only"
	allowedSelected  = "selected"
)

// selectedActions is the allow list that applies when allowed_actions is "selected".
type selectedActions struct {
	GithubOwnedAllowed bool     `json:"github_owned_allowed" yaml:"github_owned_allowed"`
	VerifiedAllowed    bool     `json:"verified_allowed" yaml:"verified_allowed"`
	PatternsAllowed    []string `json:"patterns_allowed" yaml:"patterns_allowed"`
}

// permissionResult merges the three Actions permission APIs into one view.
type permissionResult struct {
	Enabled                      bool             `json:"enabled" yaml:"enabled"`
	AllowedActions               string           `json:"allowed_actions,omitempty" yaml:"allowed_actions,omitempty"`
	Selected                     *selectedActions `json:"selected,omitempty" yaml:"selected,omitempty"`
	DefaultWorkflowPermissions   string           `json:"default_workflow_permissions" yaml:"default_workflow_permissions"`
	CanApprovePullRequestReviews bool             `json:"can_approve_pull_request_reviews" yaml:"can_approve_pull_request_reviews"`
}

// String renders permissionResult for human-mode output (used via fmt's %v).
func (r permissionResult) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Enabled:                   %t\n", r.Enabled)
	fmt.Fprintf(&b, "Allowed actions:           %s\n", r.AllowedActions)
	if r.Selected != nil {
		fmt.Fprintf(&b, "  GitHub-owned allowed:    %t\n", r.Selected.GithubOwnedAllowed)
		fmt.Fprintf(&b, "  Verified allowed:        %t\n", r.Selected.VerifiedAllowed)
		fmt.Fprintf(&b, "  Patterns allowed:        %s\n", strings.Join(r.Selected.PatternsAllowed, ", "))
	}
	fmt.Fprintf(&b, "Default workflow perms:    %s\n", r.DefaultWorkflowPermissions)
	fmt.Fprintf(&b, "Can approve PR reviews:    %t", r.CanApprovePullRequestReviews)
	return b.String()
}

func newPermissionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "permission",
		Short: "저장소의 Actions 권한 설정을 조회·수정한다",
	}

	cmd.AddCommand(newPermissionViewCmd(), newPermissionUpdateCmd())

	return cmd
}

func newPermissionViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view",
		Short: "Actions 사용 여부·허용 액션·GITHUB_TOKEN 기본 권한을 조회한다",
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
			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			result, err := fetchPermissions(cmd.Context(), client, owner, name)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}
}

// fetchPermissions gathers the three permission APIs; the allow list is only
// queried when allowed_actions is "selected" (the API rejects it otherwise).
func fetchPermissions(ctx context.Context, client *github.Client, owner, name string) (permissionResult, error) {
	var result permissionResult

	perms, _, err := client.Repositories.GetActionsPermissions(ctx, owner, name)
	if err != nil {
		return result, err
	}
	result.Enabled = perms.GetEnabled()
	result.AllowedActions = perms.GetAllowedActions()

	if result.AllowedActions == allowedSelected {
		allowed, _, err := client.Repositories.GetActionsAllowed(ctx, owner, name)
		if err != nil {
			return result, err
		}
		result.Selected = &selectedActions{
			GithubOwnedAllowed: allowed.GetGithubOwnedAllowed(),
			VerifiedAllowed:    allowed.GetVerifiedAllowed(),
			PatternsAllowed:    append([]string{}, allowed.PatternsAllowed...),
		}
	}

	def, _, err := client.Repositories.GetDefaultWorkflowPermissions(ctx, owner, name)
	if err != nil {
		return result, err
	}
	result.DefaultWorkflowPermissions = def.GetDefaultWorkflowPermissions()
	result.CanApprovePullRequestReviews = def.GetCanApprovePullRequestReviews()
	return result, nil
}

// updatePlan records which Actions permission APIs an update must call,
// decided only from the flags the user actually set.
type updatePlan struct {
	permissions bool // PUT /actions/permissions (enabled, allowed_actions)
	selected    bool // PUT /actions/permissions/selected-actions
	defaults    bool // PUT /actions/permissions/workflow

	enabled         *bool
	allowedActions  *string
	githubOwned     *bool
	verified        *bool
	patterns        []string
	patternsChanged bool
	defaultPerms    *string
	canApprove      *bool
}

// planUpdate validates the update flags and picks the APIs to call. It does
// no I/O so bad values fail before config loading.
func planUpdate(flags *pflag.FlagSet) (updatePlan, error) {
	var p updatePlan

	if flags.Changed("enabled") {
		v, _ := flags.GetBool("enabled")
		p.enabled = &v
		p.permissions = true
	}
	if flags.Changed("allowed-actions") {
		v, _ := flags.GetString("allowed-actions")
		switch v {
		case allowedAll, allowedLocalOnly, allowedSelected:
		default:
			return p, fmt.Errorf("--allowed-actions는 all, local_only, selected 중 하나여야 합니다: %q", v)
		}
		p.allowedActions = &v
		p.permissions = true
	}
	if flags.Changed("github-owned-allowed") {
		v, _ := flags.GetBool("github-owned-allowed")
		p.githubOwned = &v
		p.selected = true
	}
	if flags.Changed("verified-allowed") {
		v, _ := flags.GetBool("verified-allowed")
		p.verified = &v
		p.selected = true
	}
	if flags.Changed("patterns-allowed") {
		p.patterns, _ = flags.GetStringArray("patterns-allowed")
		p.patternsChanged = true
		p.selected = true
	}
	if flags.Changed("default-workflow-permissions") {
		v, _ := flags.GetString("default-workflow-permissions")
		if v != "read" && v != "write" {
			return p, fmt.Errorf("--default-workflow-permissions는 read 또는 write여야 합니다: %q", v)
		}
		p.defaultPerms = &v
		p.defaults = true
	}
	if flags.Changed("can-approve-pull-request-reviews") {
		v, _ := flags.GetBool("can-approve-pull-request-reviews")
		p.canApprove = &v
		p.defaults = true
	}

	if !p.permissions && !p.selected && !p.defaults {
		return p, fmt.Errorf("바꿀 항목이 없습니다: 수정할 플래그를 하나 이상 지정하세요")
	}
	if p.allowedActions != nil && *p.allowedActions != allowedSelected && p.selected {
		return p, fmt.Errorf("--github-owned-allowed·--verified-allowed·--patterns-allowed는 --allowed-actions=selected일 때만 쓸 수 있습니다")
	}
	return p, nil
}

func newPermissionUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Actions 권한 설정을 수정한다 (지정한 플래그가 속한 API만 호출)",
		Long: `Actions 권한 설정을 수정한다. 지정한 플래그가 속한 API만 호출하며 나머지는 건드리지 않는다.
허용 목록 플래그(--github-owned-allowed 등)는 allowed_actions가 selected일 때만 유효하고,
지정하지 않은 목록 항목은 현재 값을 유지한다. 끝나면 'actions permission view'와 같은 결과를 출력한다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			plan, err := planUpdate(cmd.Flags())
			if err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			if err := applyPlan(cmd.Context(), client, owner, name, plan); err != nil {
				return err
			}
			result, err := fetchPermissions(cmd.Context(), client, owner, name)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	f := cmd.Flags()
	f.Bool("enabled", false, "저장소의 Actions 사용 여부")
	f.String("allowed-actions", "", "허용할 액션 범위 (all|local_only|selected)")
	f.Bool("github-owned-allowed", false, "selected일 때 GitHub 소유 액션 허용")
	f.Bool("verified-allowed", false, "selected일 때 검증된 제작자의 액션 허용")
	f.StringArray("patterns-allowed", nil, "selected일 때 허용할 액션 패턴 (반복 지정, 지정하면 기존 목록을 대체)")
	f.String("default-workflow-permissions", "", "GITHUB_TOKEN 기본 권한 (read|write)")
	f.Bool("can-approve-pull-request-reviews", false, "워크플로우의 PR 승인 허용")

	return cmd
}

// applyPlan calls only the APIs the plan selected. The PUT endpoints replace
// whole objects, so unspecified required fields are filled from current values.
func applyPlan(ctx context.Context, client *github.Client, owner, name string, p updatePlan) error {
	if p.permissions {
		body := github.ActionsPermissionsRepository{Enabled: p.enabled, AllowedActions: p.allowedActions}
		if body.Enabled == nil {
			cur, _, err := client.Repositories.GetActionsPermissions(ctx, owner, name)
			if err != nil {
				return err
			}
			body.Enabled = cur.Enabled
		}
		if _, _, err := client.Repositories.EditActionsPermissions(ctx, owner, name, body); err != nil {
			return err
		}
	}

	if p.selected {
		cur, _, err := client.Repositories.GetActionsAllowed(ctx, owner, name)
		if err != nil {
			return err
		}
		body := github.ActionsAllowed{
			GithubOwnedAllowed: cur.GithubOwnedAllowed,
			VerifiedAllowed:    cur.VerifiedAllowed,
			PatternsAllowed:    cur.PatternsAllowed,
		}
		if p.githubOwned != nil {
			body.GithubOwnedAllowed = p.githubOwned
		}
		if p.verified != nil {
			body.VerifiedAllowed = p.verified
		}
		if p.patternsChanged {
			body.PatternsAllowed = p.patterns
		}
		if _, _, err := client.Repositories.EditActionsAllowed(ctx, owner, name, body); err != nil {
			return err
		}
	}

	if p.defaults {
		body := github.DefaultWorkflowPermissionRepository{DefaultWorkflowPermissions: p.defaultPerms, CanApprovePullRequestReviews: p.canApprove}
		if _, _, err := client.Repositories.EditDefaultWorkflowPermissions(ctx, owner, name, body); err != nil {
			return err
		}
	}
	return nil
}
