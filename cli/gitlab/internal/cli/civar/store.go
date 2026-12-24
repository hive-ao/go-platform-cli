// @author Seok Kyun. Choi.
// @since 2026-12-24
package civar

import (
	"github.com/hashicorp/go-retryablehttp"
	"github.com/xanzy/go-gitlab"
)

func projectStore(client *gitlab.Client, project string) store {
	fromAPI := func(v *gitlab.ProjectVariable) Variable {
		return Variable{v.Key, v.Value, string(v.VariableType), v.Protected, v.Masked, v.Raw, v.EnvironmentScope}
	}
	return store{
		list: func() ([]Variable, error) {
			vars, err := AllPages(func(opt gitlab.ListOptions) ([]*gitlab.ProjectVariable, *gitlab.Response, error) {
				o := gitlab.ListProjectVariablesOptions(opt)
				return client.ProjectVariables.ListVariables(project, &o)
			})
			return convert(vars, fromAPI), err
		},
		setProtected: func(key, scope string, protected bool) (Variable, error) {
			v, _, err := client.ProjectVariables.UpdateVariable(project, key, &gitlab.UpdateProjectVariableOptions{
				Protected: &protected,
				Filter:    &gitlab.VariableFilter{EnvironmentScope: scope},
			})
			if err != nil {
				return Variable{}, err
			}
			return fromAPI(v), nil
		},
	}
}

func groupStore(client *gitlab.Client, group string) store {
	fromAPI := func(v *gitlab.GroupVariable) Variable {
		return Variable{v.Key, v.Value, string(v.VariableType), v.Protected, v.Masked, v.Raw, v.EnvironmentScope}
	}
	return store{
		list: func() ([]Variable, error) {
			vars, err := AllPages(func(opt gitlab.ListOptions) ([]*gitlab.GroupVariable, *gitlab.Response, error) {
				o := gitlab.ListGroupVariablesOptions(opt)
				return client.GroupVariables.ListVariables(group, &o)
			})
			return convert(vars, fromAPI), err
		},
		setProtected: func(key, scope string, protected bool) (Variable, error) {
			v, _, err := client.GroupVariables.UpdateVariable(group, key,
				&gitlab.UpdateGroupVariableOptions{Protected: &protected}, scopeFilter(scope))
			if err != nil {
				return Variable{}, err
			}
			return fromAPI(v), nil
		},
	}
}

// scopeFilter puts filter[environment_scope] on the query. Without it GitLab
// picks one of the same-key group variables arbitrarily, and go-gitlab's
// group update options have no Filter field.
func scopeFilter(scope string) gitlab.RequestOptionFunc {
	return func(r *retryablehttp.Request) error {
		q := r.URL.Query()
		q.Set("filter[environment_scope]", scope)
		r.URL.RawQuery = q.Encode()
		return nil
	}
}

func instanceStore(client *gitlab.Client, _ string) store {
	fromAPI := func(v *gitlab.InstanceVariable) Variable {
		return Variable{Key: v.Key, Value: v.Value, Type: string(v.VariableType), Protected: v.Protected, Masked: v.Masked, Raw: v.Raw}
	}
	return store{
		list: func() ([]Variable, error) {
			vars, err := AllPages(func(opt gitlab.ListOptions) ([]*gitlab.InstanceVariable, *gitlab.Response, error) {
				o := gitlab.ListInstanceVariablesOptions(opt)
				return client.InstanceVariables.ListVariables(&o)
			})
			return convert(vars, fromAPI), err
		},
		setProtected: func(key, _ string, protected bool) (Variable, error) {
			v, _, err := client.InstanceVariables.UpdateVariable(key, &gitlab.UpdateInstanceVariableOptions{Protected: &protected})
			if err != nil {
				return Variable{}, err
			}
			return fromAPI(v), nil
		},
	}
}

func convert[T any](in []T, f func(T) Variable) []Variable {
	out := make([]Variable, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}
