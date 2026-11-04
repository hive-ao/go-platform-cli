// @author Seok Kyun. Choi.
// @since 2026-10-20
package pipeline

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
)

// newCreateCmd returns `pipeline create`. The SDK deliberately does not wrap
// pipeline creation, so this calls go-gitlab's Pipelines.CreatePipeline directly.
func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "브랜치·태그(ref)로 새 파이프라인을 실행한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			ref, _ := flags.GetString("ref")
			vars, _ := flags.GetStringArray("var")
			inputArgs, _ := flags.GetStringArray("input")
			inputJSONArgs, _ := flags.GetStringArray("input-json")
			opts, err := buildCreatePipelineOptions(ref, vars)
			if err != nil {
				return err
			}
			inputs, err := buildCreateInputs(inputArgs, inputJSONArgs)
			if err != nil {
				return err
			}

			yes, _ := flags.GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("%s에서 ref %s로 새 파이프라인을 실행하시겠습니까? (배포 job이 돌 수 있습니다)", project, ref))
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

			var p *gitlab.Pipeline
			if len(inputs) == 0 {
				p, _, err = client.Pipelines.CreatePipeline(project, opts)
			} else {
				p, err = createPipelineWithInputs(client, project, opts, inputs)
			}
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newPipelineResult(p, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().String("ref", "", "파이프라인을 실행할 브랜치 또는 태그 (필수)")
	cmd.Flags().StringArray("var", nil, "파이프라인 변수 KEY=VALUE (여러 번 지정 가능, 값에 '='·','가 있어도 된다)")
	cmd.Flags().StringArray("input", nil, "spec:inputs 값 KEY=VALUE, 문자열로 보낸다 (여러 번 지정 가능)")
	cmd.Flags().StringArray("input-json", nil, "spec:inputs 값 KEY=<JSON>, 형 그대로 보낸다 (예: --input-json force=true)")
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}

// buildCreatePipelineOptions validates --ref and parses each --var as
// KEY=VALUE (split on the first '='; the key must be non-empty, the value may be empty).
func buildCreatePipelineOptions(ref string, vars []string) (*gitlab.CreatePipelineOptions, error) {
	if strings.TrimSpace(ref) == "" {
		return nil, errors.New("--ref는 필수입니다 (브랜치 또는 태그)")
	}

	opts := &gitlab.CreatePipelineOptions{Ref: gitlab.Ptr(ref)}
	if len(vars) == 0 {
		return opts, nil
	}

	variables := make([]*gitlab.PipelineVariableOptions, 0, len(vars))
	for _, v := range vars {
		key, value, ok := strings.Cut(v, "=")
		if !ok || strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("--var는 KEY=VALUE 형식이어야 합니다: %q", v)
		}
		variables = append(variables, &gitlab.PipelineVariableOptions{
			Key:          gitlab.Ptr(key),
			Value:        gitlab.Ptr(value),
			VariableType: gitlab.Ptr(gitlab.EnvVariableType),
		})
	}
	opts.Variables = &variables

	return opts, nil
}

// buildCreateInputs merges --input (string values) and --input-json (values
// parsed as JSON and sent as-is) into one inputs object. A key given twice
// across both flags, or a value that is not valid JSON, is an error.
func buildCreateInputs(entries, jsonEntries []string) (map[string]any, error) {
	inputs := map[string]any{}
	kvs, err := parseKeyValues("input", entries)
	if err != nil {
		return nil, err
	}
	for _, kv := range kvs {
		if _, dup := inputs[kv.Key]; dup {
			return nil, fmt.Errorf("input %q가 중복 지정되었습니다", kv.Key)
		}
		inputs[kv.Key] = kv.Value
	}
	jkvs, err := parseKeyValues("input-json", jsonEntries)
	if err != nil {
		return nil, err
	}
	for _, kv := range jkvs {
		if _, dup := inputs[kv.Key]; dup {
			return nil, fmt.Errorf("input %q가 중복 지정되었습니다", kv.Key)
		}
		var v any
		if err := json.Unmarshal([]byte(kv.Value), &v); err != nil {
			return nil, fmt.Errorf("--input-json %s의 값이 올바른 JSON이 아닙니다: %w", kv.Key, err)
		}
		inputs[kv.Key] = v
	}
	return inputs, nil
}

// createPipelineBody is the POST /projects/:id/pipeline body. go-gitlab's
// CreatePipelineOptions has no inputs field, so inputs are sent through this.
type createPipelineBody struct {
	Ref       *string                            `json:"ref"`
	Variables *[]*gitlab.PipelineVariableOptions `json:"variables,omitempty"`
	Inputs    map[string]any                     `json:"inputs"`
}

func createPipelineWithInputs(client *gitlab.Client, project string, opts *gitlab.CreatePipelineOptions, inputs map[string]any) (*gitlab.Pipeline, error) {
	body := createPipelineBody{Ref: opts.Ref, Variables: opts.Variables, Inputs: inputs}
	var p gitlab.Pipeline
	if _, err := call(client, "POST", fmt.Sprintf("projects/%s/pipeline", gitlab.PathEscape(project)), body, &p); err != nil {
		return nil, err
	}
	return &p, nil
}
