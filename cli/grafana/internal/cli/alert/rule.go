// @author Seok Kyun. Choi.
// @since 2026-08-23
package alert

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

// newRuleCmd returns the `rule` command with its list/view subcommands.
func newRuleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rule",
		Short: "알림 규칙을 조회한다",
	}

	cmd.AddCommand(newRuleListCmd(), newRuleViewCmd())

	return cmd
}

// ruleListItem is the human/JSON/YAML view of a single entry in an alert
// rule list.
type ruleListItem struct {
	UID          string `json:"uid" yaml:"uid"`
	Title        string `json:"title" yaml:"title"`
	FolderUID    string `json:"folder_uid" yaml:"folder_uid"`
	RuleGroup    string `json:"rule_group" yaml:"rule_group"`
	IsPaused     bool   `json:"is_paused" yaml:"is_paused"`
	NoDataState  string `json:"no_data_state" yaml:"no_data_state"`
	ExecErrState string `json:"exec_err_state" yaml:"exec_err_state"`
}

// ruleListResult is the human/JSON/YAML view of `alert rule list`. It
// implements output.Tabler for human-mode table rendering.
type ruleListResult []ruleListItem

func newRuleListResult(rules []api.AlertRule) ruleListResult {
	items := make(ruleListResult, len(rules))
	for i, r := range rules {
		items[i] = ruleListItem{
			UID: r.UID, Title: r.Title, FolderUID: r.FolderUID, RuleGroup: r.RuleGroup,
			IsPaused: r.IsPaused, NoDataState: r.NoDataState, ExecErrState: r.ExecErrState,
		}
	}
	return items
}

// Header implements output.Tabler.
func (l ruleListResult) Header() []string {
	return []string{"UID", "TITLE", "RULE_GROUP", "PAUSED"}
}

// Rows implements output.Tabler.
func (l ruleListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.UID, r.Title, r.RuleGroup, strconv.FormatBool(r.IsPaused)}
	}
	return rows
}

func newRuleListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "알림 규칙 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			rules, err := client.ListAlertRules()
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newRuleListResult(rules), nil)
		},
	}
}

// ruleResult is the human/JSON/YAML view of `alert rule view`.
type ruleResult struct {
	UID          string            `json:"uid" yaml:"uid"`
	Title        string            `json:"title" yaml:"title"`
	FolderUID    string            `json:"folder_uid" yaml:"folder_uid"`
	RuleGroup    string            `json:"rule_group" yaml:"rule_group"`
	Condition    string            `json:"condition" yaml:"condition"`
	For          string            `json:"for" yaml:"for"`
	NoDataState  string            `json:"no_data_state" yaml:"no_data_state"`
	ExecErrState string            `json:"exec_err_state" yaml:"exec_err_state"`
	IsPaused     bool              `json:"is_paused" yaml:"is_paused"`
	Labels       map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty" yaml:"annotations,omitempty"`
}

func newRuleResult(r *api.AlertRule) ruleResult {
	return ruleResult{
		UID: r.UID, Title: r.Title, FolderUID: r.FolderUID, RuleGroup: r.RuleGroup,
		Condition: r.Condition, For: r.For, NoDataState: r.NoDataState, ExecErrState: r.ExecErrState,
		IsPaused: r.IsPaused, Labels: r.Labels, Annotations: r.Annotations,
	}
}

// String renders ruleResult for human-mode output (used via fmt's %v).
func (r ruleResult) String() string {
	return fmt.Sprintf(
		"UID:            %s\nTitle:          %s\nFolder UID:     %s\nRule Group:     %s\nCondition:      %s\nFor:            %s\nNo Data State:  %s\nExec Err State: %s\nPaused:         %t",
		r.UID, r.Title, r.FolderUID, r.RuleGroup, r.Condition, r.For, r.NoDataState, r.ExecErrState, r.IsPaused,
	)
}

func newRuleViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <uid>",
		Short: "알림 규칙 상세를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			rule, err := client.GetAlertRule(args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newRuleResult(rule), nil)
		},
	}
}
