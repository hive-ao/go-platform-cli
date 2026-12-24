// @author Seok Kyun. Choi.
// @since 2026-12-24
package project

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/civar"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// tagCreateLevels are the --create-level values of `protected-tag add`.
var tagCreateLevels = map[string]gitlab.AccessLevelValue{
	"no_one":     gitlab.NoPermissions,
	"developer":  gitlab.DeveloperPermissions,
	"maintainer": gitlab.MaintainerPermissions,
}

// newProtectedTagCmd returns the `protected-tag` command. Unprotecting is
// intentionally absent.
func newProtectedTagCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "protected-tag",
		Short: "보호 태그를 조회·추가한다",
	}
	cmd.AddCommand(newProtectedTagListCmd(), newProtectedTagAddCmd())
	return cmd
}

// protectedTagResult is the human/JSON/YAML view of a protected tag rule.
type protectedTagResult struct {
	Name         string   `json:"name" yaml:"name"`
	CreateLevels []string `json:"create_levels" yaml:"create_levels"`
}

func newProtectedTagResult(t *gitlab.ProtectedTag) protectedTagResult {
	r := protectedTagResult{Name: t.Name, CreateLevels: []string{}}
	for _, a := range t.CreateAccessLevels {
		r.CreateLevels = append(r.CreateLevels, accessName(a))
	}
	return r
}

func accessName(a *gitlab.TagAccessDescription) string {
	switch {
	case a.UserID != 0:
		return fmt.Sprintf("user:%d", a.UserID)
	case a.GroupID != 0:
		return fmt.Sprintf("group:%d", a.GroupID)
	}
	for name, level := range tagCreateLevels {
		if level == a.AccessLevel {
			return name
		}
	}
	return fmt.Sprintf("level:%d", a.AccessLevel)
}

// String renders protectedTagResult for human-mode output.
func (r protectedTagResult) String() string {
	return fmt.Sprintf("Name:          %s\nCreate levels: %s", r.Name, strings.Join(r.CreateLevels, ", "))
}

type protectedTagListResult []protectedTagResult

// Header implements output.Tabler.
func (l protectedTagListResult) Header() []string { return []string{"NAME", "CREATE LEVELS"} }

// Rows implements output.Tabler.
func (l protectedTagListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, strings.Join(r.CreateLevels, ", ")}
	}
	return rows
}

type protectedTagAddResult struct {
	protectedTagResult `yaml:",inline"`
	Changed            bool `json:"changed" yaml:"changed"`
}

// String renders protectedTagAddResult for human-mode output.
func (r protectedTagAddResult) String() string {
	state := "추가함"
	if !r.Changed {
		state = "그대로 (같은 규칙이 있어 요청을 보내지 않음)"
	}
	return r.protectedTagResult.String() + "\n결과:          " + state
}

func tagClient(cmd *cobra.Command) (*config.Config, *gitlab.Client, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, nil, err
	}
	client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
	return cfg, client, err
}

func listProtectedTags(client *gitlab.Client, project string) ([]*gitlab.ProtectedTag, error) {
	return civar.AllPages(func(opt gitlab.ListOptions) ([]*gitlab.ProtectedTag, *gitlab.Response, error) {
		o := gitlab.ListProtectedTagsOptions(opt)
		return client.ProtectedTags.ListProtectedTags(project, &o)
	})
}

func newProtectedTagListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <group/project>",
		Short: "보호 태그 목록을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := tagClient(cmd)
			if err != nil {
				return err
			}
			tags, err := listProtectedTags(client, args[0])
			if err != nil {
				return err
			}
			out := make(protectedTagListResult, len(tags))
			for i, t := range tags {
				out[i] = newProtectedTagResult(t)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, out, nil)
		},
	}
}

func newProtectedTagAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <group/project> <패턴>",
		Short: "보호 태그를 추가한다 (있는 규칙은 바꾸지 않는다)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, _ := cmd.Flags().GetString("create-level")
			level, ok := tagCreateLevels[raw]
			if !ok {
				return fmt.Errorf("--create-level은 no_one | developer | maintainer 중 하나를 주세요: %q", raw)
			}
			cfg, client, err := tagClient(cmd)
			if err != nil {
				return err
			}
			project, pattern := args[0], args[1]
			tags, err := listProtectedTags(client, project)
			if err != nil {
				return err
			}
			write := func(t *gitlab.ProtectedTag, changed bool) error {
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, protectedTagAddResult{newProtectedTagResult(t), changed}, nil)
			}
			for _, t := range tags {
				if t.Name != pattern {
					continue
				}
				if a := t.CreateAccessLevels; len(a) == 1 && a[0].UserID == 0 && a[0].GroupID == 0 && a[0].AccessLevel == level {
					return write(t, false)
				}
				return fmt.Errorf("보호 태그 %q가 다른 규칙으로 이미 있어 바꾸지 않았습니다. 지금 만들 수 있는 권한: %s",
					pattern, strings.Join(newProtectedTagResult(t).CreateLevels, ", "))
			}
			t, _, err := client.ProtectedTags.ProtectRepositoryTags(project, &gitlab.ProtectRepositoryTagsOptions{
				Name: &pattern, CreateAccessLevel: &level,
			})
			if err != nil {
				return err
			}
			return write(t, true)
		},
	}
	cmd.Flags().String("create-level", "", "태그를 만들 수 있는 권한: no_one | developer | maintainer (필수)")
	return cmd
}
