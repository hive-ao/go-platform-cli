// @author Seok Kyun. Choi.
// @since 2026-10-20
package workflow

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// workflowRunResult is the human/JSON/YAML view of a workflow_dispatch
// request. The dispatch API returns 204 without the new run id, so the new
// run must be found with `run list --branch <ref> --event workflow_dispatch`.
type workflowRunResult struct {
	Workflow   string `json:"workflow" yaml:"workflow"`
	Ref        string `json:"ref" yaml:"ref"`
	Dispatched bool   `json:"dispatched" yaml:"dispatched"`
	RunsURL    string `json:"runs_url" yaml:"runs_url"`
}

// String renders workflowRunResult for human-mode output (used via fmt's %v).
func (r workflowRunResult) String() string {
	return fmt.Sprintf("Workflow:   %s\nRef:        %s\nDispatched: %t\nRuns:       %s", r.Workflow, r.Ref, r.Dispatched, r.RunsURL)
}

// parseWorkflowArg treats an all-digit argument as a workflow ID and anything
// else as a workflow file name (e.g. deploy.yml).
func parseWorkflowArg(s string) (id int64, file string, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, "", fmt.Errorf("워크플로우 파일명 또는 ID가 비어 있습니다")
	}
	if n, perr := strconv.ParseInt(s, 10, 64); perr == nil {
		if n <= 0 {
			return 0, "", fmt.Errorf("워크플로우 ID는 양수여야 합니다: %s", s)
		}
		return n, "", nil
	}
	return 0, s, nil
}

// parseInputs turns repeated KEY=VALUE flags into workflow_dispatch inputs.
// Only the first '=' splits, so values may contain '='.
func parseInputs(pairs []string) (map[string]interface{}, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	inputs := make(map[string]interface{}, len(pairs))
	for _, p := range pairs {
		key, value, ok := strings.Cut(p, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, fmt.Errorf("--input은 KEY=VALUE 형식이어야 합니다: %q", p)
		}
		if _, dup := inputs[key]; dup {
			return nil, fmt.Errorf("--input 키가 중복됐습니다: %s", key)
		}
		inputs[key] = value
	}
	return inputs, nil
}

// runsURL builds the web page listing the workflow's runs. host is the
// configured Enterprise host (empty means github.com); an /api/v3 suffix is
// dropped because the web UI lives at the host root.
func runsURL(host, owner, repo, file string) string {
	base := "https://github.com"
	if host != "" {
		base = strings.TrimSuffix(strings.TrimRight(host, "/"), "/api/v3")
	}
	u := fmt.Sprintf("%s/%s/%s/actions", base, owner, repo)
	if file != "" {
		u += "/workflows/" + file
	}
	return u
}

func newRunCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <workflow-file|id>",
		Short: "워크플로우를 브랜치·태그로 수동 실행한다 (workflow_dispatch)",
		Long: `워크플로우를 브랜치·태그로 수동 실행한다 (workflow_dispatch).

인자가 숫자면 워크플로우 ID, 아니면 파일명(deploy.yml)으로 본다.
워크플로우에 on.workflow_dispatch가 있어야 한다. API가 새 run ID를 돌려주지 않으므로
새 run은 'run list --branch <ref> --event workflow_dispatch'로 찾는다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flags := cmd.Flags()
			ref, _ := flags.GetString("ref")
			ref = strings.TrimSpace(ref)
			if ref == "" {
				return fmt.Errorf("--ref(브랜치 또는 태그)는 필수입니다")
			}
			pairs, _ := flags.GetStringArray("input")
			inputs, err := parseInputs(pairs)
			if err != nil {
				return err
			}
			id, file, err := parseWorkflowArg(args[0])
			if err != nil {
				return err
			}

			cfg, err := config.Load(flags)
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(flags)
			if err != nil {
				return err
			}

			yes, _ := flags.GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("%s/%s의 워크플로우 %s를 %s에서 실행하시겠습니까? (배포가 일어날 수 있습니다)", owner, name, args[0], ref))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			event := github.CreateWorkflowDispatchEventRequest{Ref: ref, Inputs: inputs}
			if file != "" {
				_, err = client.Actions.CreateWorkflowDispatchEventByFileName(cmd.Context(), owner, name, file, event)
			} else {
				_, err = client.Actions.CreateWorkflowDispatchEventByID(cmd.Context(), owner, name, id, event)
			}
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, workflowRunResult{
				Workflow:   strings.TrimSpace(args[0]),
				Ref:        ref,
				Dispatched: true,
				RunsURL:    runsURL(cfg.Default.Host, owner, name, file),
			}, nil)
		},
	}

	cmd.Flags().String("ref", "", "실행할 브랜치 또는 태그 (필수)")
	cmd.Flags().StringArray("input", nil, "workflow_dispatch 입력 KEY=VALUE (반복 지정)")
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}
