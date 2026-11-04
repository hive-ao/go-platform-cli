// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/tfjson"
)

func newWorkspaceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workspace",
		Short: "워크스페이스 목록·현재·만들기·고르기, 지우기(기본으로 막힘)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(newWorkspaceListCmd(), newWorkspaceShowCmd(), newWorkspaceNewCmd(), newWorkspaceSelectCmd(), newWorkspaceDeleteCmd())
	return cmd
}

func newWorkspaceListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "워크스페이스 목록 (terraform workspace list)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			spec := runner.Spec{Sub: []string{"workspace", "list"}}
			r, err := cliutil.Runner(cmd)
			if err != nil {
				return err
			}
			if !cliutil.Structured(cmd) {
				_, err := stream(cmd, r, spec)
				return err
			}
			res, err := capture(cmd, r, spec)
			if err != nil {
				return err
			}
			ws := tfjson.ParseWorkspaces(res.Stdout)
			return cliutil.WriteResult(cmd, ws, &agent.Meta{Total: len(ws)})
		},
	}
}

func newWorkspaceShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "현재 워크스페이스 (terraform workspace show)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runText(cmd, runner.Spec{Sub: []string{"workspace", "show"}}, func(o *opResult) {
				o.Workspace = strings.TrimSpace(o.Output)
			})
		},
	}
}

func newWorkspaceNewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "new <이름>",
		Short: "워크스페이스를 만들고 고른다 (terraform workspace new)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runText(cmd, runner.Spec{Sub: []string{"workspace", "new"}, Args: args}, func(o *opResult) { o.Workspace = args[0] })
		},
	}
}

func newWorkspaceSelectCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "select <이름>",
		Short: "워크스페이스를 고른다 (terraform workspace select)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runText(cmd, runner.Spec{Sub: []string{"workspace", "select"}, Args: args}, func(o *opResult) { o.Workspace = args[0] })
		},
	}
}

func newWorkspaceDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <이름>",
		Short: "워크스페이스와 그 상태를 지운다 (terraform workspace delete) — 기본으로 막힘",
		Long: `워크스페이스와 그 상태를 지운다. 기본으로 막혀 있다 — allow.yaml의 terraform-cli 목록에 "workspace delete".
--force(관리 중인 리소스가 남아 있어도 지움 — 그 인프라를 더는 추적할 수 없다)는 "workspace delete --force"도
있어야 한다. 열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			force, _ := cmd.Flags().GetBool("force")
			a := []string{}
			var flags []string
			if force {
				a = append(a, "-force")
				flags = append(flags, "force")
			}
			return guarded(cmd, "워크스페이스의 상태가 지워진다",
				fmt.Sprintf("워크스페이스 %s를 지우시겠습니까? (되돌릴 수 없습니다)", args[0]), false,
				runner.Spec{Sub: []string{"workspace", "delete"}, Args: append(a, args...)},
				func(o *opResult) { o.Workspace = args[0] }, flags...)
		},
	}
	cmd.Flags().Bool("force", false, "관리 중인 리소스가 남아 있어도 지운다 (-force, 따로 허용 필요)")
	cliutil.AddYesFlag(cmd)
	return cmd
}
