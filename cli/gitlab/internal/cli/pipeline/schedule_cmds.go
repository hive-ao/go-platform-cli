// @author Seok Kyun. Choi.
// @since 2026-10-24
package pipeline

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newScheduleListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "프로젝트의 파이프라인 스케줄 목록을 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, project, err := scheduleEnv(cmd)
			if err != nil {
				return err
			}
			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			items, err := listSchedules(client, project)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newScheduleListResult(items), nil)
		},
	}
}

func newScheduleViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <schedule-id>",
		Short: "파이프라인 스케줄 상세(입력 inputs·변수 포함)를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, project, err := scheduleEnv(cmd)
			if err != nil {
				return err
			}
			id, err := parseID("스케줄 ID", args[0])
			if err != nil {
				return err
			}
			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			s, err := getSchedule(client, project, id)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newScheduleResult(s), nil)
		},
	}
}

func newScheduleCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "파이프라인 스케줄을 만든다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, project, err := scheduleEnv(cmd)
			if err != nil {
				return err
			}
			f := cmd.Flags()
			ref, _ := f.GetString("ref")
			cron, _ := f.GetString("cron")
			desc, _ := f.GetString("description")
			inputs, _ := f.GetStringArray("input")
			vars, _ := f.GetStringArray("var")
			body, kvs, err := buildScheduleCreate(ref, cron, desc, cliutil.OptionalString(f, "cron-timezone"), cliutil.OptionalBool(f, "active"), inputs, vars)
			if err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			var s scheduleDTO
			if _, err := call(client, "POST", schedulesPath(project), body, &s); err != nil {
				return err
			}
			if len(kvs) > 0 {
				if err := upsertScheduleVariables(client, project, s.ID, nil, kvs); err != nil {
					return fmt.Errorf("스케줄 #%d는 만들어졌지만 %w", s.ID, err)
				}
			}
			out, err := getSchedule(client, project, s.ID)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newScheduleResult(out), nil)
		},
	}

	cmd.Flags().String("ref", "", "스케줄이 실행할 브랜치 또는 태그 (필수)")
	cmd.Flags().String("cron", "", "cron 식 (필수, 예: \"0 3 * * *\")")
	cmd.Flags().String("description", "", "스케줄 설명 (필수)")
	cmd.Flags().String("cron-timezone", "", "cron 시간대 (예: Asia/Seoul)")
	cmd.Flags().Bool("active", true, "활성 여부 (--active=false로 비활성 생성)")
	cmd.Flags().StringArray("input", nil, "스케줄 입력 KEY=VALUE (여러 번 지정 가능)")
	cmd.Flags().StringArray("var", nil, "스케줄 변수 KEY=VALUE (여러 번 지정 가능)")

	return cmd
}

func newScheduleUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <schedule-id>",
		Short: "파이프라인 스케줄을 수정한다 (준 플래그만 바뀐다)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, project, err := scheduleEnv(cmd)
			if err != nil {
				return err
			}
			id, err := parseID("스케줄 ID", args[0])
			if err != nil {
				return err
			}
			f := cmd.Flags()
			rawInputs, _ := f.GetStringArray("input")
			rawVars, _ := f.GetStringArray("var")
			inputs, err := scheduleInputs(rawInputs)
			if err != nil {
				return err
			}
			vars, err := parseKeyValues("var", rawVars)
			if err != nil {
				return err
			}
			body := scheduleUpdateBody{
				Description:  cliutil.OptionalString(f, "description"),
				Ref:          cliutil.OptionalString(f, "ref"),
				Cron:         cliutil.OptionalString(f, "cron"),
				CronTimezone: cliutil.OptionalString(f, "cron-timezone"),
				Active:       cliutil.OptionalBool(f, "active"),
				Inputs:       inputs,
			}
			unset, _ := f.GetStringArray("unset-var")
			if len(unset) > 0 {
				if err := cliutil.Guard(cmd, "스케줄 변수와 그 값이 사라진다", "unset-var"); err != nil {
					return err
				}
			}
			if err := checkUnsetVars(unset, vars); err != nil {
				return err
			}
			if body.empty() && len(vars) == 0 && len(unset) == 0 {
				return errScheduleNothingToUpdate
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			var cur *scheduleDTO
			if len(vars) > 0 || len(unset) > 0 {
				if cur, err = getSchedule(client, project, id); err != nil {
					return err
				}
				if err := requireScheduleVariables(cur.Variables, unset); err != nil {
					return err
				}
			}
			if !body.empty() {
				if _, err := call(client, "PUT", schedulePath(project, id), body, nil); err != nil {
					return err
				}
			}
			if len(vars) > 0 {
				if err := upsertScheduleVariables(client, project, id, cur.Variables, vars); err != nil {
					return err
				}
			}
			if err := unsetScheduleVariables(client, project, id, unset); err != nil {
				return err
			}
			out, err := getSchedule(client, project, id)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newScheduleResult(out), nil)
		},
	}

	cmd.Flags().String("description", "", "스케줄 설명")
	cmd.Flags().String("ref", "", "브랜치 또는 태그")
	cmd.Flags().String("cron", "", "cron 식")
	cmd.Flags().String("cron-timezone", "", "cron 시간대")
	cmd.Flags().Bool("active", true, "활성 여부 (--active=false로 비활성)")
	cmd.Flags().StringArray("input", nil, "스케줄 입력 KEY=VALUE — 그 이름만 넣거나 바꾼다 (여러 번 지정 가능)")
	cmd.Flags().StringArray("var", nil, "스케줄 변수 KEY=VALUE — 있으면 수정, 없으면 생성 (여러 번 지정 가능)")
	cmd.Flags().StringArray("unset-var", nil, "스케줄 변수 KEY 떼기 — 스케줄에 있는 키만, --var로 다시 붙일 수 있다 (여러 번 지정 가능)")

	return cmd
}

func newScheduleRunCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <schedule-id>",
		Short: "파이프라인 스케줄을 지금 실행한다 (배포 job이 돌 수 있다)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, project, err := scheduleEnv(cmd)
			if err != nil {
				return err
			}
			id, err := parseID("스케줄 ID", args[0])
			if err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("%s의 스케줄 #%d를 지금 실행하시겠습니까? (배포 job이 돌 수 있습니다)", project, id))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			if _, err := call(client, "POST", schedulePath(project, id)+"/play", nil, nil); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, scheduleRunResult{ScheduleID: id, Message: "스케줄 실행을 요청했습니다"}, nil)
		},
	}

	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}

// scheduleEnv loads the config and resolves the target project.
func scheduleEnv(cmd *cobra.Command) (*config.Config, string, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, "", err
	}
	project, err := cliutil.ProjectPath(cmd.Flags())
	if err != nil {
		return nil, "", err
	}
	return cfg, project, nil
}

// scheduleRunResult is the human/JSON/YAML view of `schedule run`.
type scheduleRunResult struct {
	ScheduleID int    `json:"schedule_id" yaml:"schedule_id"`
	Message    string `json:"message" yaml:"message"`
}

// String renders scheduleRunResult for human-mode output.
func (r scheduleRunResult) String() string {
	return fmt.Sprintf("Schedule: #%d\n%s", r.ScheduleID, r.Message)
}

// scheduleResult is the human/JSON/YAML view of a single pipeline schedule.
type scheduleResult struct {
	ID           int               `json:"id" yaml:"id"`
	Description  string            `json:"description" yaml:"description"`
	Ref          string            `json:"ref" yaml:"ref"`
	Cron         string            `json:"cron" yaml:"cron"`
	CronTimezone string            `json:"cron_timezone" yaml:"cron_timezone"`
	Active       bool              `json:"active" yaml:"active"`
	NextRunAt    string            `json:"next_run_at" yaml:"next_run_at"`
	Owner        string            `json:"owner" yaml:"owner"`
	LastPipeline string            `json:"last_pipeline" yaml:"last_pipeline"`
	Inputs       map[string]string `json:"inputs" yaml:"inputs"`
	Variables    map[string]string `json:"variables" yaml:"variables"`
}

// String renders scheduleResult for human-mode output (used via fmt's %v).
func (r scheduleResult) String() string {
	return fmt.Sprintf(
		"ID:          #%d\nDescription: %s\nRef:         %s\nCron:        %s (%s)\nActive:      %t\nNext Run:    %s\nOwner:       %s\nLast:        %s\nInputs:      %s\nVariables:   %s",
		r.ID, r.Description, r.Ref, r.Cron, r.CronTimezone, r.Active, r.NextRunAt, r.Owner, r.LastPipeline, joinMap(r.Inputs), joinMap(r.Variables),
	)
}

func joinMap(m map[string]string) string {
	if len(m) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(m))
	for k, v := range m {
		parts = append(parts, k+"="+v)
	}
	// map order is random; sort for stable output
	sort.Strings(parts)
	return strings.Join(parts, ", ")
}

func newScheduleResult(s *scheduleDTO) scheduleResult {
	r := scheduleResult{
		ID:           s.ID,
		Description:  s.Description,
		Ref:          s.Ref,
		Cron:         s.Cron,
		CronTimezone: s.CronTimezone,
		Active:       s.Active,
		NextRunAt:    s.NextRunAt,
		Owner:        s.Owner.Username,
		Inputs:       map[string]string{},
		Variables:    map[string]string{},
	}
	if s.LastPipeline != nil {
		r.LastPipeline = fmt.Sprintf("#%d %s", s.LastPipeline.ID, s.LastPipeline.Status)
	}
	for _, in := range s.Inputs {
		r.Inputs[in.Name] = in.Value
	}
	for _, v := range s.Variables {
		r.Variables[v.Key] = v.Value
	}
	return r
}

// scheduleListResult is the human/JSON/YAML view of a schedule list; it
// implements output.Tabler for human-mode table rendering.
type scheduleListResult []scheduleResult

func newScheduleListResult(items []scheduleDTO) scheduleListResult {
	out := make(scheduleListResult, len(items))
	for i := range items {
		out[i] = newScheduleResult(&items[i])
	}
	return out
}

// Header implements output.Tabler.
func (l scheduleListResult) Header() []string {
	return []string{"ID", "DESCRIPTION", "REF", "CRON", "ACTIVE", "NEXT RUN"}
}

// Rows implements output.Tabler.
func (l scheduleListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("#%d", r.ID), r.Description, r.Ref, r.Cron, fmt.Sprint(r.Active), r.NextRunAt}
	}
	return rows
}
