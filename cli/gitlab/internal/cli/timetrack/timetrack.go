// @author Seok Kyun. Choi.
// @since 2026-07-26
package timetrack

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// NewCommand returns a `time` command wired to entity (issue or merge
// request) — mr and issue each mount this under their own command tree
// since GitLab's time-tracking API is identical for both. idLabel names the
// positional ID argument in help text (e.g. "MR IID", "이슈 IID").
func NewCommand(entity api.TimeTrackingEntity, idLabel string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "time",
		Short: "시간 추정치·소요 시간을 조회·기록한다",
	}

	cmd.AddCommand(
		newGetCmd(entity, idLabel),
		newEstimateCmd(entity, idLabel),
		newResetEstimateCmd(entity, idLabel),
		newSpendCmd(entity, idLabel),
		newResetSpendCmd(entity, idLabel),
	)

	return cmd
}

func parseID(label, s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s는 숫자여야 합니다: %s", label, s)
	}
	return id, nil
}

// timeStatsResult is the human/JSON/YAML view of TimeStats.
type timeStatsResult struct {
	TimeEstimate        int    `json:"time_estimate_seconds" yaml:"time_estimate_seconds"`
	HumanTimeEstimate   string `json:"human_time_estimate" yaml:"human_time_estimate"`
	TotalTimeSpent      int    `json:"total_time_spent_seconds" yaml:"total_time_spent_seconds"`
	HumanTotalTimeSpent string `json:"human_total_time_spent" yaml:"human_total_time_spent"`
}

// String renders timeStatsResult for human-mode output.
func (r timeStatsResult) String() string {
	return fmt.Sprintf(
		"Time Estimate: %s\nTime Spent:    %s",
		orDash(r.HumanTimeEstimate), orDash(r.HumanTotalTimeSpent),
	)
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func newTimeStatsResult(t *gitlab.TimeStats) timeStatsResult {
	return timeStatsResult{
		TimeEstimate:        t.TimeEstimate,
		HumanTimeEstimate:   t.HumanTimeEstimate,
		TotalTimeSpent:      t.TotalTimeSpent,
		HumanTotalTimeSpent: t.HumanTotalTimeSpent,
	}
}

func newClient(cmd *cobra.Command) (*gitlab.Client, *config.Config, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, nil, err
	}
	client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
	if err != nil {
		return nil, nil, err
	}
	return client, cfg, nil
}

func newGetCmd(entity api.TimeTrackingEntity, idLabel string) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "현재 추정치·누적 소요 시간을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			id, err := parseID(idLabel, args[0])
			if err != nil {
				return err
			}

			stats, err := api.GetTimeSpent(client, entity, project, id)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTimeStatsResult(stats), nil)
		},
	}
}

func newEstimateCmd(entity api.TimeTrackingEntity, idLabel string) *cobra.Command {
	return &cobra.Command{
		Use:   "estimate <id> <duration>",
		Short: `시간 추정치를 설정한다 (duration 예: "3h30m")`,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			id, err := parseID(idLabel, args[0])
			if err != nil {
				return err
			}

			stats, err := api.SetTimeEstimate(client, entity, project, id, args[1])
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTimeStatsResult(stats), nil)
		},
	}
}

func newResetEstimateCmd(entity api.TimeTrackingEntity, idLabel string) *cobra.Command {
	return &cobra.Command{
		Use:   "reset-estimate <id>",
		Short: "시간 추정치를 초기화한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "기록된 추정치가 사라진다"); err != nil {
				return err
			}
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			id, err := parseID(idLabel, args[0])
			if err != nil {
				return err
			}

			stats, err := api.ResetTimeEstimate(client, entity, project, id)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTimeStatsResult(stats), nil)
		},
	}
}

func newSpendCmd(entity api.TimeTrackingEntity, idLabel string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "spend <id> <duration>",
		Short: `소요 시간을 기록한다 (duration 예: "1h30m")`,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			id, err := parseID(idLabel, args[0])
			if err != nil {
				return err
			}
			summary, _ := cmd.Flags().GetString("summary")

			stats, err := api.AddSpentTime(client, entity, project, id, args[1], summary)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTimeStatsResult(stats), nil)
		},
	}
	cmd.Flags().String("summary", "", "기록에 남길 메모")
	return cmd
}

func newResetSpendCmd(entity api.TimeTrackingEntity, idLabel string) *cobra.Command {
	return &cobra.Command{
		Use:   "reset-spend <id>",
		Short: "기록된 소요 시간을 초기화한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "기록된 소요 시간이 사라진다"); err != nil {
				return err
			}
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			id, err := parseID(idLabel, args[0])
			if err != nil {
				return err
			}

			stats, err := api.ResetSpentTime(client, entity, project, id)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTimeStatsResult(stats), nil)
		},
	}
}
