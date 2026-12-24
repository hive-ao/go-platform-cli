// @author Seok Kyun. Choi.
// @since 2026-12-24
package civar

import (
	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// Level is where variables live: a project, a group or the instance.
type Level struct {
	noun      string
	target    string // 위치 인자 이름. 인스턴스는 없다
	envScoped bool
	open      func(client *gitlab.Client, target string) store
}

var (
	Project  = Level{noun: "프로젝트", target: "<group/project>", envScoped: true, open: projectStore}
	Group    = Level{noun: "그룹", target: "<group>", envScoped: true, open: groupStore}
	Instance = Level{noun: "인스턴스", open: instanceStore}
)

func (l Level) openStore(cmd *cobra.Command, target string) (*config.Config, store, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, store{}, err
	}
	client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
	if err != nil {
		return nil, store{}, err
	}
	return cfg, l.open(client, target), nil
}

// NewListCommand returns the `variable list` command of level l.
func NewListCommand(l Level) *cobra.Command {
	use, args := "list", cobra.NoArgs
	if l.target != "" {
		use, args = "list "+l.target, cobra.ExactArgs(1)
	}
	return &cobra.Command{
		Use:   use,
		Short: l.noun + " CI/CD 변수 목록을 조회한다 (값 제외)",
		Args:  args,
		RunE: func(cmd *cobra.Command, args []string) error {
			target := ""
			if l.target != "" {
				target = args[0]
			}
			cfg, s, err := l.openStore(cmd, target)
			if err != nil {
				return err
			}
			vars, err := s.list()
			if err != nil {
				return err
			}
			out := make(ListResult, len(vars))
			for i, v := range vars {
				out[i] = NewResult(v)
			}
			var data any = out
			if !l.envScoped {
				data = instanceListResult(out)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, data, nil)
		},
	}
}

// NewProtectCommand returns the `variable protect` command of level l. It is
// reversible (--off), so it has neither a guard nor a prompt.
func NewProtectCommand(l Level) *cobra.Command {
	use, args := "protect <KEY>", cobra.ExactArgs(1)
	if l.target != "" {
		use, args = "protect "+l.target+" <KEY>", cobra.ExactArgs(2)
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: l.noun + " CI/CD 변수의 Protected만 바꾼다 (값은 보내지도 출력하지도 않는다)",
		Args:  args,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, key := "", args[len(args)-1]
			if l.target != "" {
				target = args[0]
			}
			cfg, s, err := l.openStore(cmd, target)
			if err != nil {
				return err
			}
			var scope *string
			if l.envScoped {
				scope = cliutil.OptionalString(cmd.Flags(), "environment-scope")
			}
			off, _ := cmd.Flags().GetBool("off")
			res, err := protect(s, key, scope, !off)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, nil)
		},
	}
	cmd.Flags().Bool("off", false, "Protected를 끈다")
	if l.envScoped {
		cmd.Flags().String("environment-scope", "", "같은 KEY가 여러 scope에 있을 때 고른다")
	}
	return cmd
}
