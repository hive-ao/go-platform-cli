// @author Seok Kyun. Choi.
// @since 2026-10-24
package workflow

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// workflowStateResult is the human/JSON/YAML view of an enable/disable call.
type workflowStateResult struct {
	Workflow string `json:"workflow" yaml:"workflow"`
	State    string `json:"state" yaml:"state"`
}

// String renders workflowStateResult for human-mode output (used via fmt's %v).
func (r workflowStateResult) String() string {
	return fmt.Sprintf("Workflow: %s\nState:    %s", r.Workflow, r.State)
}

// newToggleCmd builds `workflow enable` (enable=true) or `workflow disable`.
// Neither prompts: the two directions undo each other.
func newToggleCmd(enable bool) *cobra.Command {
	use, short, state := "disable <workflow-file|id>", "워크플로우를 비활성화한다", "disabled_manually"
	if enable {
		use, short, state = "enable <workflow-file|id>", "워크플로우를 활성화한다", "active"
	}

	return &cobra.Command{
		Use:   use,
		Short: short,
		Long:  short + ".\n\n인자가 숫자면 워크플로우 ID, 아니면 파일명(deploy.yml)으로 본다.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, file, err := parseWorkflowArg(args[0])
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

			ctx := cmd.Context()
			switch {
			case enable && file != "":
				_, err = client.Actions.EnableWorkflowByFileName(ctx, owner, name, file)
			case enable:
				_, err = client.Actions.EnableWorkflowByID(ctx, owner, name, id)
			case file != "":
				_, err = client.Actions.DisableWorkflowByFileName(ctx, owner, name, file)
			default:
				_, err = client.Actions.DisableWorkflowByID(ctx, owner, name, id)
			}
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, workflowStateResult{Workflow: strings.TrimSpace(args[0]), State: state}, nil)
		},
	}
}
