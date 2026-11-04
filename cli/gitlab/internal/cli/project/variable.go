// @author Seok Kyun. Choi.
// @since 2026-10-26
package project

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
)

// newVariableCmd returns the `variable` command with its list/set
// subcommands. Values are never printed and delete is intentionally absent.
func newVariableCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "variable",
		Short: "프로젝트 CI/CD 변수를 조회·등록한다 (값은 출력하지 않는다)",
	}

	cmd.AddCommand(newVariableListCmd(), newVariableSetCmd())

	return cmd
}

// variableResult is the human/JSON/YAML view of a CI variable — no value.
type variableResult struct {
	Key              string `json:"key" yaml:"key"`
	Type             string `json:"type" yaml:"type"`
	Protected        bool   `json:"protected" yaml:"protected"`
	Masked           bool   `json:"masked" yaml:"masked"`
	Raw              bool   `json:"raw" yaml:"raw"`
	EnvironmentScope string `json:"environment_scope" yaml:"environment_scope"`
}

// String renders variableResult for human-mode output (used via fmt's %v).
func (r variableResult) String() string {
	return fmt.Sprintf(
		"Key:   %s\nType:  %s\nProtected: %t\nMasked:    %t\nRaw:       %t\nScope: %s",
		r.Key, r.Type, r.Protected, r.Masked, r.Raw, r.EnvironmentScope,
	)
}

func newVariableResult(v *gitlab.ProjectVariable) variableResult {
	return variableResult{
		Key:              v.Key,
		Type:             string(v.VariableType),
		Protected:        v.Protected,
		Masked:           v.Masked,
		Raw:              v.Raw,
		EnvironmentScope: v.EnvironmentScope,
	}
}

// variableListResult implements output.Tabler for human-mode rendering.
type variableListResult []variableResult

// Header implements output.Tabler.
func (l variableListResult) Header() []string {
	return []string{"KEY", "TYPE", "PROTECTED", "MASKED", "RAW", "SCOPE"}
}

// Rows implements output.Tabler.
func (l variableListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Key, r.Type, fmt.Sprint(r.Protected), fmt.Sprint(r.Masked), fmt.Sprint(r.Raw), r.EnvironmentScope}
	}
	return rows
}

func newVariableListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <group/project>",
		Short: "프로젝트의 CI/CD 변수 목록을 조회한다 (값 제외)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			vars, _, err := client.ProjectVariables.ListVariables(args[0], &gitlab.ListProjectVariablesOptions{PerPage: 100})
			if err != nil {
				return err
			}
			out := make(variableListResult, len(vars))
			for i, v := range vars {
				out[i] = newVariableResult(v)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, out, nil)
		},
	}
}

func newVariableSetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <group/project> <KEY>",
		Short: "CI/CD 변수를 등록한다 — 같은 KEY·scope가 있으면 고친다",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			f := cmd.Flags()

			value, err := resolveVariableValue(cmd)
			if err != nil {
				return err
			}
			varType, _ := f.GetString("type")
			if varType != "env_var" && varType != "file" {
				return fmt.Errorf("--type은 env_var | file 이어야 합니다: %q", varType)
			}
			scope, _ := f.GetString("environment-scope")
			protected, _ := f.GetBool("protected")
			masked, _ := f.GetBool("masked")
			raw, _ := f.GetBool("raw")
			vt := gitlab.VariableTypeValue(varType)

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			project, key := args[0], args[1]
			_, resp, err := client.ProjectVariables.GetVariable(project, key, &gitlab.GetProjectVariableOptions{
				Filter: &gitlab.VariableFilter{EnvironmentScope: scope},
			})

			var v *gitlab.ProjectVariable
			switch {
			case err == nil:
				v, _, err = client.ProjectVariables.UpdateVariable(project, key, &gitlab.UpdateProjectVariableOptions{
					Value: &value, VariableType: &vt, Protected: &protected, Masked: &masked, Raw: &raw,
					EnvironmentScope: &scope,
					Filter:           &gitlab.VariableFilter{EnvironmentScope: scope},
				})
			case resp != nil && resp.StatusCode == http.StatusNotFound:
				v, _, err = client.ProjectVariables.CreateVariable(project, &gitlab.CreateProjectVariableOptions{
					Key: &key, Value: &value, VariableType: &vt, Protected: &protected, Masked: &masked, Raw: &raw,
					EnvironmentScope: &scope,
				})
			}
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newVariableResult(v), nil)
		},
	}

	cmd.Flags().String("value", "", "변수 값 (--value-file과 둘 중 하나)")
	cmd.Flags().String("value-file", "", "값을 읽을 파일 (- 는 표준 입력, 끝 개행 하나는 뗀다)")
	cmd.Flags().Bool("protected", false, "보호 브랜치·태그에서만 노출")
	cmd.Flags().Bool("masked", false, "job 로그에서 값을 가린다")
	cmd.Flags().Bool("raw", false, "값 안의 $ 변수 확장을 끈다")
	cmd.Flags().String("type", "env_var", "env_var | file")
	cmd.Flags().String("environment-scope", "*", "적용할 환경 scope")

	return cmd
}

// resolveVariableValue returns the value from exactly one of --value and
// --value-file (- reads stdin). A single trailing newline is trimmed from
// file input.
func resolveVariableValue(cmd *cobra.Command) (string, error) {
	f := cmd.Flags()
	hasValue, hasFile := f.Changed("value"), f.Changed("value-file")
	if hasValue == hasFile {
		return "", errors.New("--value와 --value-file 중 정확히 하나를 주세요")
	}
	if hasValue {
		return f.GetString("value")
	}

	file, _ := f.GetString("value-file")
	var data []byte
	var err error
	if file == "-" {
		data, err = io.ReadAll(cmd.InOrStdin())
	} else {
		data, err = os.ReadFile(file)
	}
	if err != nil {
		return "", err
	}
	s := string(data)
	if strings.HasSuffix(s, "\r\n") {
		return s[:len(s)-2], nil
	}
	return strings.TrimSuffix(s, "\n"), nil
}
