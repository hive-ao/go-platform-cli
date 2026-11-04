// @author Seok Kyun. Choi.
// @since 2026-10-09
package ecs

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// NewCommand returns the `ecs` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "ecs", Short: "ECS 서비스·태스크를 조회한다"}
	cmd.AddCommand(newServicesCmd(), newTasksCmd())
	return cmd
}

type servicesResult struct {
	Services []awscli.ECSService `json:"services"`
}

// Header implements output.Tabler.
func (r servicesResult) Header() []string {
	return []string{"SERVICE", "STATUS", "DESIRED", "RUNNING", "PENDING", "LAUNCH", "TASK_DEFINITION", "DEPLOYMENTS"}
}

// Rows implements output.Tabler.
func (r servicesResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Services))
	for _, s := range r.Services {
		deps := make([]string, 0, len(s.Deployments))
		for _, d := range s.Deployments {
			deps = append(deps, fmt.Sprintf("%s/%s(%d/%d)", d.Status, d.RolloutState, d.Running, d.Desired))
		}
		rows = append(rows, []string{s.Name, s.Status, fmt.Sprint(s.Desired), fmt.Sprint(s.Running), fmt.Sprint(s.Pending),
			s.LaunchType, s.TaskDefinition, strings.Join(deps, " ")})
	}
	return rows
}

type tasksResult struct {
	Tasks []awscli.ECSTask `json:"tasks"`
}

// Header implements output.Tabler.
func (r tasksResult) Header() []string {
	return []string{"TASK", "GROUP", "LAST", "DESIRED", "HEALTH", "STARTED", "STOP_REASON", "TASK_DEFINITION"}
}

// Rows implements output.Tabler.
func (r tasksResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Tasks))
	for _, t := range r.Tasks {
		started := ""
		if t.StartedAt != nil {
			started = cliutil.Time(*t.StartedAt)
		}
		rows = append(rows, []string{t.ID, t.Group, t.LastStatus, t.DesiredStatus, t.Health, started, t.StoppedReason, t.TaskDefinition})
	}
	return rows
}

func newServicesCmd() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "services <cluster>",
		Short: "클러스터의 서비스 — 원하는 수·실행 수·배포 상태",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				list, err := c.ListECSServices(ctx, args[0], limit)
				if err != nil {
					return nil, nil, err
				}
				if list == nil {
					list = []awscli.ECSService{}
				}
				return servicesResult{list}, &cliutil.Meta{Total: len(list)}, nil
			})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 건수 (기본 50, 최대 500)")
	return cmd
}

func newTasksCmd() *cobra.Command {
	var service string
	var limit int
	cmd := &cobra.Command{
		Use:   "tasks <cluster>",
		Short: "클러스터의 태스크 (--service로 좁힌다)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				list, err := c.ListECSTasks(ctx, args[0], service, limit)
				if err != nil {
					return nil, nil, err
				}
				if list == nil {
					list = []awscli.ECSTask{}
				}
				return tasksResult{list}, &cliutil.Meta{Total: len(list)}, nil
			})
		},
	}
	cmd.Flags().StringVar(&service, "service", "", "서비스 이름")
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 건수 (기본 50, 최대 500)")
	return cmd
}
