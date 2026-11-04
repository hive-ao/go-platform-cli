// @author Seok Kyun. Choi.
// @since 2026-07-26
package resourceevents

import (
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// Fetchers bundles the three entity-specific (issue vs merge request) SDK
// list functions so mr/issue can each mount the same `events` command by
// passing their own set — GitLab's history API shape is identical for both,
// but xanzy/go-gitlab exposes them as separate methods per entity.
type Fetchers struct {
	Labels     func(client *gitlab.Client, projectPath string, iid, page, perPage int) ([]*gitlab.LabelEvent, error)
	States     func(client *gitlab.Client, projectPath string, iid, page, perPage int) ([]*gitlab.StateEvent, error)
	Milestones func(client *gitlab.Client, projectPath string, iid, page, perPage int) ([]*gitlab.MilestoneEvent, error)
}

// NewCommand returns an `events` command (read-only) that lists the
// label/state/milestone change history of an issue or merge request,
// selected via --type.
func NewCommand(f Fetchers, idLabel string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "events <id>",
		Short: "라벨/상태/마일스톤 변경 이력을 조회한다 (--type으로 종류 선택)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("%s는 숫자여야 합니다: %s", idLabel, args[0])
			}

			flags := cmd.Flags()
			eventType, _ := flags.GetString("type")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			switch eventType {
			case "label":
				events, err := f.Labels(client, project, id, page, perPage)
				if err != nil {
					return err
				}
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newLabelEventResult(events), nil)
			case "state":
				events, err := f.States(client, project, id, page, perPage)
				if err != nil {
					return err
				}
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newStateEventResult(events), nil)
			case "milestone":
				events, err := f.Milestones(client, project, id, page, perPage)
				if err != nil {
					return err
				}
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMilestoneEventResult(events), nil)
			default:
				return fmt.Errorf("--type은 label|state|milestone 중 하나여야 합니다: %q", eventType)
			}
		},
	}

	cmd.Flags().String("type", "label", "이력 종류 (label|state|milestone)")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}

type labelEventItem struct {
	ID        int    `json:"id" yaml:"id"`
	Action    string `json:"action" yaml:"action"`
	Label     string `json:"label" yaml:"label"`
	CreatedAt string `json:"created_at" yaml:"created_at"`
}

type labelEventResult []labelEventItem

func newLabelEventResult(events []*gitlab.LabelEvent) labelEventResult {
	results := make(labelEventResult, len(events))
	for i, e := range events {
		results[i] = labelEventItem{ID: e.ID, Action: e.Action, Label: e.Label.Name, CreatedAt: formatTime(e.CreatedAt)}
	}
	return results
}

func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

// Header implements output.Tabler.
func (l labelEventResult) Header() []string { return []string{"ID", "ACTION", "LABEL", "CREATED"} }

// Rows implements output.Tabler.
func (l labelEventResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("%d", r.ID), r.Action, r.Label, r.CreatedAt}
	}
	return rows
}

type stateEventItem struct {
	ID        int    `json:"id" yaml:"id"`
	State     string `json:"state" yaml:"state"`
	CreatedAt string `json:"created_at" yaml:"created_at"`
}

type stateEventResult []stateEventItem

func newStateEventResult(events []*gitlab.StateEvent) stateEventResult {
	results := make(stateEventResult, len(events))
	for i, e := range events {
		results[i] = stateEventItem{ID: e.ID, State: string(e.State), CreatedAt: formatTime(e.CreatedAt)}
	}
	return results
}

// Header implements output.Tabler.
func (l stateEventResult) Header() []string { return []string{"ID", "STATE", "CREATED"} }

// Rows implements output.Tabler.
func (l stateEventResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("%d", r.ID), r.State, r.CreatedAt}
	}
	return rows
}

type milestoneEventItem struct {
	ID        int    `json:"id" yaml:"id"`
	Action    string `json:"action" yaml:"action"`
	CreatedAt string `json:"created_at" yaml:"created_at"`
}

type milestoneEventResult []milestoneEventItem

func newMilestoneEventResult(events []*gitlab.MilestoneEvent) milestoneEventResult {
	results := make(milestoneEventResult, len(events))
	for i, e := range events {
		results[i] = milestoneEventItem{ID: e.ID, Action: e.Action, CreatedAt: formatTime(e.CreatedAt)}
	}
	return results
}

// Header implements output.Tabler.
func (l milestoneEventResult) Header() []string { return []string{"ID", "ACTION", "CREATED"} }

// Rows implements output.Tabler.
func (l milestoneEventResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("%d", r.ID), r.Action, r.CreatedAt}
	}
	return rows
}
