// @author Seok Kyun. Choi.
// @since 2026-10-24
package project

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
)

// overrideRoles are the accepted values of ci_pipeline_variables_minimum_override_role.
var overrideRoles = []string{"no_one_allowed", "developer", "maintainer", "owner"}

// newCICmd returns the `ci` command with its view/update subcommands. It is
// kept apart from `project update` because that one carries --apply-config.
//
// go-gitlab v0.108.0 lacks ci_pipeline_variables_minimum_override_role, so
// both subcommands read and write projects/:id with this package's own structs.
func newCICmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ci",
		Short: "GitLab 프로젝트의 CI/CD 설정을 조회·수정한다",
	}

	cmd.AddCommand(newCIViewCmd(), newCIUpdateCmd())

	return cmd
}

// ciSettings is the CI/CD subset of GET/PUT projects/:id.
type ciSettings struct {
	Path                    string `json:"path_with_namespace"`
	OverrideRole            string `json:"ci_pipeline_variables_minimum_override_role"`
	RestrictUserDefinedVars bool   `json:"restrict_user_defined_variables"`
	CIConfigPath            string `json:"ci_config_path"`
	BuildTimeout            int    `json:"build_timeout"`
	DefaultGitDepth         int    `json:"ci_default_git_depth"`
}

// ciUpdateBody carries only the fields the user passed.
type ciUpdateBody struct {
	OverrideRole            *string `json:"ci_pipeline_variables_minimum_override_role,omitempty"`
	RestrictUserDefinedVars *bool   `json:"restrict_user_defined_variables,omitempty"`
	CIConfigPath            *string `json:"ci_config_path,omitempty"`
	BuildTimeout            *int    `json:"build_timeout,omitempty"`
	DefaultGitDepth         *int    `json:"ci_default_git_depth,omitempty"`
}

func (b ciUpdateBody) empty() bool {
	return b.OverrideRole == nil && b.RestrictUserDefinedVars == nil && b.CIConfigPath == nil && b.BuildTimeout == nil && b.DefaultGitDepth == nil
}

// validate rejects an unknown role before any API call.
func (b ciUpdateBody) validate() error {
	if b.OverrideRole != nil && !slices.Contains(overrideRoles, *b.OverrideRole) {
		return fmt.Errorf("--pipeline-variables-minimum-override-role은 %s 중 하나여야 합니다: %q", strings.Join(overrideRoles, "|"), *b.OverrideRole)
	}
	if b.BuildTimeout != nil && *b.BuildTimeout <= 0 {
		return fmt.Errorf("--build-timeout은 1 이상의 초 단위여야 합니다: %d", *b.BuildTimeout)
	}
	if b.DefaultGitDepth != nil && *b.DefaultGitDepth < 0 {
		return fmt.Errorf("--default-git-depth는 0 이상이어야 합니다: %d", *b.DefaultGitDepth)
	}
	return nil
}

func projectURLPath(project string) string {
	return "projects/" + gitlab.PathEscape(project)
}

func getCISettings(client *gitlab.Client, project string) (*ciSettings, error) {
	var s ciSettings
	if err := ciCall(client, "GET", projectURLPath(project), nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func ciCall(client *gitlab.Client, method, path string, body, out any) error {
	req, err := client.NewRequest(method, path, body, nil)
	if err != nil {
		return err
	}
	_, err = client.Do(req, out)
	return err
}

func newCIViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <group/project>",
		Short: "프로젝트의 CI/CD 설정을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			s, err := getCISettings(client, args[0])
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCIResult(s), nil)
		},
	}
}

func newCIUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <group/project>",
		Short: "프로젝트의 CI/CD 설정을 수정한다 (준 플래그만 바뀐다)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			f := cmd.Flags()
			body := ciUpdateBody{
				OverrideRole:            cliutil.OptionalString(f, "pipeline-variables-minimum-override-role"),
				RestrictUserDefinedVars: cliutil.OptionalBool(f, "restrict-user-defined-variables"),
				CIConfigPath:            cliutil.OptionalString(f, "ci-config-path"),
				BuildTimeout:            cliutil.OptionalInt(f, "build-timeout"),
				DefaultGitDepth:         cliutil.OptionalInt(f, "default-git-depth"),
			}
			if body.empty() {
				return fmt.Errorf("수정할 항목이 없습니다 (--pipeline-variables-minimum-override-role·--restrict-user-defined-variables·--ci-config-path·--build-timeout·--default-git-depth 중 하나 이상)")
			}
			if err := body.validate(); err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			var s ciSettings
			if err := ciCall(client, "PUT", projectURLPath(args[0]), body, &s); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCIResult(&s), nil)
		},
	}

	cmd.Flags().String("pipeline-variables-minimum-override-role", "", "파이프라인 변수를 쓸 수 있는 최소 역할: "+strings.Join(overrideRoles, " | "))
	cmd.Flags().Bool("restrict-user-defined-variables", false, "사용자 정의 변수 제한 (구 설정)")
	cmd.Flags().String("ci-config-path", "", "CI 설정 파일 경로 (예: .gitlab-ci.yml)")
	cmd.Flags().Int("build-timeout", 0, "job 타임아웃(초)")
	cmd.Flags().Int("default-git-depth", 0, "기본 git clone 깊이 (0 = 전체)")

	return cmd
}

// ciResult is the human/JSON/YAML view of a project's CI/CD settings.
type ciResult struct {
	Path                    string `json:"path" yaml:"path"`
	OverrideRole            string `json:"pipeline_variables_minimum_override_role" yaml:"pipeline_variables_minimum_override_role"`
	RestrictUserDefinedVars bool   `json:"restrict_user_defined_variables" yaml:"restrict_user_defined_variables"`
	CIConfigPath            string `json:"ci_config_path" yaml:"ci_config_path"`
	BuildTimeout            int    `json:"build_timeout_seconds" yaml:"build_timeout_seconds"`
	DefaultGitDepth         int    `json:"default_git_depth" yaml:"default_git_depth"`
}

// String renders ciResult for human-mode output (used via fmt's %v).
func (r ciResult) String() string {
	return fmt.Sprintf(
		"Path:                       %s\nPipeline Variables Role:    %s\nRestrict User Variables:    %t\nCI Config Path:             %s\nBuild Timeout:              %ds\nDefault Git Depth:          %d",
		r.Path, r.OverrideRole, r.RestrictUserDefinedVars, r.CIConfigPath, r.BuildTimeout, r.DefaultGitDepth,
	)
}

func newCIResult(s *ciSettings) ciResult {
	return ciResult{
		Path:                    s.Path,
		OverrideRole:            s.OverrideRole,
		RestrictUserDefinedVars: s.RestrictUserDefinedVars,
		CIConfigPath:            s.CIConfigPath,
		BuildTimeout:            s.BuildTimeout,
		DefaultGitDepth:         s.DefaultGitDepth,
	}
}
