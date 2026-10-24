// @author Seok Kyun. Choi.
// @since 2026-10-24
package pipeline

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// newScheduleCmd returns the `schedule` command with its list/view/create/
// update/run subcommands. Deletion is intentionally not offered.
//
// go-gitlab v0.108.0 has no `inputs` field for pipeline schedules, so the
// requests here go through client.NewRequest/Do with this package's own
// structs (see schedule_api.go).
func newScheduleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schedule",
		Short: "GitLab 파이프라인 스케줄을 조회·생성·수정·즉시 실행한다",
	}

	cmd.AddCommand(newScheduleListCmd(), newScheduleViewCmd(), newScheduleCreateCmd(), newScheduleUpdateCmd(), newScheduleRunCmd())

	return cmd
}

// parseKeyValues parses KEY=VALUE entries of the repeatable flag `flag`.
// It splits on the first '='; the key must be non-empty, the value may be empty.
func parseKeyValues(flag string, entries []string) ([]keyValue, error) {
	out := make([]keyValue, 0, len(entries))
	for _, e := range entries {
		key, value, ok := strings.Cut(e, "=")
		if !ok || strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("--%s는 KEY=VALUE 형식이어야 합니다: %q", flag, e)
		}
		out = append(out, keyValue{Key: key, Value: value})
	}
	return out, nil
}

type keyValue struct {
	Key   string
	Value string
}

// scheduleInputs converts --input entries to the API's [{name,value}] shape.
func scheduleInputs(entries []string) ([]scheduleInput, error) {
	kvs, err := parseKeyValues("input", entries)
	if err != nil {
		return nil, err
	}
	var inputs []scheduleInput
	for _, kv := range kvs {
		inputs = append(inputs, scheduleInput{Name: kv.Key, Value: kv.Value})
	}
	return inputs, nil
}

// buildScheduleCreate validates the `schedule create` flags and returns the
// request body plus the variables to add after the schedule exists.
func buildScheduleCreate(ref, cron, description string, tz *string, active *bool, inputs, vars []string) (*scheduleCreateBody, []keyValue, error) {
	var missing []string
	if strings.TrimSpace(ref) == "" {
		missing = append(missing, "--ref")
	}
	if strings.TrimSpace(cron) == "" {
		missing = append(missing, "--cron")
	}
	if strings.TrimSpace(description) == "" {
		missing = append(missing, "--description")
	}
	if len(missing) > 0 {
		return nil, nil, fmt.Errorf("%s는 필수입니다", strings.Join(missing, "·"))
	}

	in, err := scheduleInputs(inputs)
	if err != nil {
		return nil, nil, err
	}
	kvs, err := parseKeyValues("var", vars)
	if err != nil {
		return nil, nil, err
	}

	return &scheduleCreateBody{
		Description:  description,
		Ref:          ref,
		Cron:         cron,
		CronTimezone: tz,
		Active:       active,
		Inputs:       in,
	}, kvs, nil
}

var errScheduleNothingToUpdate = errors.New("수정할 항목이 없습니다 (--description·--ref·--cron·--cron-timezone·--active·--input·--var 중 하나 이상)")
