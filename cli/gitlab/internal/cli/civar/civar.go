// @author Seok Kyun. Choi.
// @since 2026-12-24

// Package civar holds what the project, group and instance CI/CD variable
// commands share: the value-less result, full listing and the Protected
// toggle. Variable values are only ever compared in memory.
package civar

import (
	"fmt"
	"strings"

	"github.com/xanzy/go-gitlab"
)

// Variable is a CI variable of any level as read from GitLab. It carries the
// value, so it is never written out — use Result.
type Variable struct {
	Key              string
	Value            string
	Type             string
	Protected        bool
	Masked           bool
	Raw              bool
	EnvironmentScope string // 인스턴스 변수는 비어 있다
}

// Result is the human/JSON/YAML view of a CI variable — no value.
type Result struct {
	Key              string `json:"key" yaml:"key"`
	Type             string `json:"type" yaml:"type"`
	Protected        bool   `json:"protected" yaml:"protected"`
	Masked           bool   `json:"masked" yaml:"masked"`
	Raw              bool   `json:"raw" yaml:"raw"`
	EnvironmentScope string `json:"environment_scope,omitempty" yaml:"environment_scope,omitempty"`
}

// NewResult drops the value from v.
func NewResult(v Variable) Result {
	return Result{
		Key: v.Key, Type: v.Type, Protected: v.Protected, Masked: v.Masked, Raw: v.Raw,
		EnvironmentScope: v.EnvironmentScope,
	}
}

// String renders Result for human-mode output (used via fmt's %v).
func (r Result) String() string {
	s := fmt.Sprintf(
		"Key:   %s\nType:  %s\nProtected: %t\nMasked:    %t\nRaw:       %t",
		r.Key, r.Type, r.Protected, r.Masked, r.Raw,
	)
	if r.EnvironmentScope != "" {
		s += "\nScope: " + r.EnvironmentScope
	}
	return s
}

// ListResult implements output.Tabler for project and group variables.
type ListResult []Result

// Header implements output.Tabler.
func (l ListResult) Header() []string {
	return []string{"KEY", "TYPE", "PROTECTED", "MASKED", "RAW", "SCOPE"}
}

// Rows implements output.Tabler.
func (l ListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Key, r.Type, fmt.Sprint(r.Protected), fmt.Sprint(r.Masked), fmt.Sprint(r.Raw), r.EnvironmentScope}
	}
	return rows
}

// instanceListResult is ListResult without the SCOPE column.
type instanceListResult []Result

// Header implements output.Tabler.
func (l instanceListResult) Header() []string { return ListResult(nil).Header()[:5] }

// Rows implements output.Tabler.
func (l instanceListResult) Rows() [][]string {
	rows := ListResult(l).Rows()
	for i := range rows {
		rows[i] = rows[i][:5]
	}
	return rows
}

// ProtectResult is the outcome of the Protected toggle.
type ProtectResult struct {
	Result  `yaml:",inline"`
	Changed bool `json:"changed" yaml:"changed"`
}

// String renders ProtectResult for human-mode output.
func (r ProtectResult) String() string {
	state := "바꿈"
	if !r.Changed {
		state = "그대로 (이미 원하는 상태라 요청을 보내지 않음)"
	}
	return r.Result.String() + "\n결과:      " + state
}

// AllPages calls fetch from the first page until GitLab reports no next one.
func AllPages[T any](fetch func(opt gitlab.ListOptions) ([]T, *gitlab.Response, error)) ([]T, error) {
	var all []T
	opt := gitlab.ListOptions{Page: 1, PerPage: 100}
	for {
		items, resp, err := fetch(opt)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if resp == nil || resp.NextPage == 0 {
			return all, nil
		}
		opt.Page = resp.NextPage
	}
}

// store is the access to one level's variables.
type store struct {
	list func() ([]Variable, error)
	// setProtected sends only `protected` for the variable (key, scope) and
	// returns GitLab's answer.
	setProtected func(key, scope string, protected bool) (Variable, error)
}

// protect turns Protected of one variable on or off. scope is nil when
// --environment-scope was not given.
func protect(s store, key string, scope *string, want bool) (ProtectResult, error) {
	vars, err := s.list()
	if err != nil {
		return ProtectResult{}, err
	}

	var sameKey, matches []Variable
	var scopes []string
	for _, v := range vars {
		if v.Key != key {
			continue
		}
		sameKey = append(sameKey, v)
		scopes = append(scopes, fmt.Sprintf("%q", v.EnvironmentScope))
		if scope == nil || v.EnvironmentScope == *scope {
			matches = append(matches, v)
		}
	}
	switch {
	case len(sameKey) == 0:
		return ProtectResult{}, fmt.Errorf("변수 %q가 없습니다", key)
	case len(matches) == 0:
		return ProtectResult{}, fmt.Errorf("변수 %q에 scope %q가 없습니다. 있는 scope: %s", key, *scope, strings.Join(scopes, ", "))
	case len(matches) > 1:
		return ProtectResult{}, fmt.Errorf("변수 %q가 여러 개라 바꾸지 않았습니다. --environment-scope로 고르세요: %s", key, strings.Join(scopes, ", "))
	}

	before := matches[0]
	if before.Protected == want {
		return ProtectResult{Result: NewResult(before)}, nil
	}
	after, err := s.setProtected(key, before.EnvironmentScope, want)
	if err != nil {
		return ProtectResult{}, err
	}
	if diff := changedFields(before, after, want); len(diff) > 0 {
		return ProtectResult{}, fmt.Errorf("변수 %q의 수정 응답이 예상과 다릅니다. 달라진 칸: %s — GitLab 웹에서 확인하세요", key, strings.Join(diff, ", "))
	}
	return ProtectResult{Result: NewResult(after), Changed: true}, nil
}

// changedFields names what differs between before and after other than the
// requested Protected change. Names only, never the contents.
func changedFields(before, after Variable, want bool) []string {
	var diff []string
	for _, f := range []struct {
		name    string
		changed bool
	}{
		{"protected", after.Protected != want},
		{"environment_scope", after.EnvironmentScope != before.EnvironmentScope},
		{"variable_type", after.Type != before.Type},
		{"masked", after.Masked != before.Masked},
		{"raw", after.Raw != before.Raw},
		{"value", after.Value != before.Value},
	} {
		if f.changed {
			diff = append(diff, f.name)
		}
	}
	return diff
}
