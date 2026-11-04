// @author Seok Kyun. Choi.
// @since 2026-10-24
package pipeline

import (
	"errors"
	"fmt"
	"strings"

	"github.com/xanzy/go-gitlab"
)

// scheduleInput is one pipeline schedule input ({name,value}); GitLab's
// schedule API takes and returns inputs as an array of these.
type scheduleInput struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type scheduleVariable struct {
	Key          string `json:"key"`
	Value        string `json:"value"`
	VariableType string `json:"variable_type"`
}

// scheduleDTO is the GET/POST/PUT response of a pipeline schedule.
type scheduleDTO struct {
	ID           int    `json:"id"`
	Description  string `json:"description"`
	Ref          string `json:"ref"`
	Cron         string `json:"cron"`
	CronTimezone string `json:"cron_timezone"`
	NextRunAt    string `json:"next_run_at"`
	Active       bool   `json:"active"`
	Owner        struct {
		Username string `json:"username"`
	} `json:"owner"`
	LastPipeline *struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
	} `json:"last_pipeline"`
	Inputs    []scheduleInput    `json:"inputs"`
	Variables []scheduleVariable `json:"variables"`
}

type scheduleCreateBody struct {
	Description  string          `json:"description"`
	Ref          string          `json:"ref"`
	Cron         string          `json:"cron"`
	CronTimezone *string         `json:"cron_timezone,omitempty"`
	Active       *bool           `json:"active,omitempty"`
	Inputs       []scheduleInput `json:"inputs,omitempty"`
}

type scheduleUpdateBody struct {
	Description  *string         `json:"description,omitempty"`
	Ref          *string         `json:"ref,omitempty"`
	Cron         *string         `json:"cron,omitempty"`
	CronTimezone *string         `json:"cron_timezone,omitempty"`
	Active       *bool           `json:"active,omitempty"`
	Inputs       []scheduleInput `json:"inputs,omitempty"`
}

func (b scheduleUpdateBody) empty() bool {
	return b.Description == nil && b.Ref == nil && b.Cron == nil && b.CronTimezone == nil && b.Active == nil && len(b.Inputs) == 0
}

type scheduleVariableBody struct {
	Key          string `json:"key,omitempty"`
	Value        string `json:"value"`
	VariableType string `json:"variable_type,omitempty"`
}

func schedulesPath(project string) string {
	return fmt.Sprintf("projects/%s/pipeline_schedules", gitlab.PathEscape(project))
}

func schedulePath(project string, id int) string {
	return fmt.Sprintf("%s/%d", schedulesPath(project), id)
}

// call sends one request and decodes the JSON response into out (may be nil).
func call(client *gitlab.Client, method, path string, body, out any) (*gitlab.Response, error) {
	req, err := client.NewRequest(method, path, body, nil)
	if err != nil {
		return nil, err
	}
	return client.Do(req, out)
}

func listSchedules(client *gitlab.Client, project string) ([]scheduleDTO, error) {
	var all []scheduleDTO
	opt := &gitlab.ListOptions{Page: 1, PerPage: 100}
	for {
		var page []scheduleDTO
		resp, err := call(client, "GET", schedulesPath(project), opt, &page)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		if resp.NextPage == 0 {
			return all, nil
		}
		opt.Page = resp.NextPage
	}
}

func getSchedule(client *gitlab.Client, project string, id int) (*scheduleDTO, error) {
	var s scheduleDTO
	if _, err := call(client, "GET", schedulePath(project, id), nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// upsertScheduleVariables edits the variable when the schedule already has
// the key and creates it otherwise.
func upsertScheduleVariables(client *gitlab.Client, project string, id int, existing []scheduleVariable, vars []keyValue) error {
	have := make(map[string]bool, len(existing))
	for _, v := range existing {
		have[v.Key] = true
	}
	base := schedulePath(project, id) + "/variables"
	for _, kv := range vars {
		var err error
		if have[kv.Key] {
			_, err = call(client, "PUT", base+"/"+gitlab.PathEscape(kv.Key), scheduleVariableBody{Value: kv.Value}, nil)
		} else {
			_, err = call(client, "POST", base, scheduleVariableBody{Key: kv.Key, Value: kv.Value, VariableType: "env_var"}, nil)
		}
		if err != nil {
			return fmt.Errorf("스케줄 변수 %s: %w", kv.Key, err)
		}
	}
	return nil
}

// checkUnsetVars rejects empty keys and keys also given to --var.
func checkUnsetVars(unset []string, vars []keyValue) error {
	set := make(map[string]bool, len(vars))
	for _, kv := range vars {
		set[kv.Key] = true
	}
	for _, k := range unset {
		if strings.TrimSpace(k) == "" {
			return errors.New("--unset-var는 KEY여야 합니다")
		}
		if set[k] {
			return fmt.Errorf("--var와 --unset-var에 같은 키를 함께 줄 수 없습니다: %q", k)
		}
	}
	return nil
}

// requireScheduleVariables fails when a key to unset is not on the schedule.
func requireScheduleVariables(existing []scheduleVariable, keys []string) error {
	have := make(map[string]bool, len(existing))
	for _, v := range existing {
		have[v.Key] = true
	}
	for _, k := range keys {
		if !have[k] {
			return fmt.Errorf("스케줄에 없는 변수입니다: %q", k)
		}
	}
	return nil
}

// unsetScheduleVariables detaches the variables from the schedule; the
// schedule itself is untouched and the variable can be re-added with --var.
func unsetScheduleVariables(client *gitlab.Client, project string, id int, keys []string) error {
	for _, k := range keys {
		path := schedulePath(project, id) + "/variables/" + gitlab.PathEscape(k)
		if _, err := call(client, "DELETE", path, nil, nil); err != nil {
			return fmt.Errorf("스케줄 변수 %s 떼기: %w", k, err)
		}
	}
	return nil
}
