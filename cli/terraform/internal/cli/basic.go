// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/tfjson"
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "terraform 버전과 선택된 공급자 버전 (terraform version)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := cliutil.Runner(cmd)
			if err != nil {
				return err
			}
			spec := runner.Spec{Sub: []string{"version"}}
			if !cliutil.Structured(cmd) {
				_, err := stream(cmd, r, spec)
				return err
			}
			spec.JSON = true
			res, err := capture(cmd, r, spec)
			if err != nil {
				return err
			}
			v, err := tfjson.Decode(res.Stdout)
			if err != nil {
				return &cliutil.TerraformError{Command: "version", ExitCode: res.ExitCode, Message: messageOr("version", res, err)}
			}
			return cliutil.WriteResult(cmd, v, nil)
		},
	}
}

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "작업 디렉터리 초기화 — 백엔드·공급자·모듈 (terraform init)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var a []string
			bcs, _ := cmd.Flags().GetStringArray("backend-config")
			for _, bc := range bcs {
				a = append(a, "-backend-config="+bc)
			}
			if v, _ := cmd.Flags().GetBool("upgrade"); v {
				a = append(a, "-upgrade")
			}
			if v, _ := cmd.Flags().GetBool("reconfigure"); v {
				a = append(a, "-reconfigure")
			}
			return runText(cmd, runner.Spec{Sub: []string{"init"}, Input: true, Args: a}, nil)
		},
	}
	cmd.Flags().StringArray("backend-config", nil, "백엔드 설정 파일 또는 키=값 (-backend-config, 여러 번)")
	cmd.Flags().Bool("upgrade", false, "공급자·모듈을 제약 안에서 최신으로 (-upgrade)")
	cmd.Flags().Bool("reconfigure", false, "기존 백엔드 설정을 무시하고 다시 설정 — 상태를 옮기지 않는다 (-reconfigure)")
	return cmd
}

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "설정 검사 (terraform validate) — 오류가 있으면 terraform 오류(진단 포함)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := cliutil.Runner(cmd)
			if err != nil {
				return err
			}
			spec := runner.Spec{Sub: []string{"validate"}}
			if !cliutil.Structured(cmd) {
				_, err := stream(cmd, r, spec)
				return err
			}
			spec.JSON = true
			res, err := r.Capture(cmd.Context(), spec)
			if err != nil {
				return err
			}
			v, perr := tfjson.ParseValidate(res.Stdout)
			if perr != nil {
				return &cliutil.TerraformError{Command: "validate", ExitCode: res.ExitCode, Stderr: string(res.Stderr), Message: messageOr("validate", res, perr)}
			}
			if res.ExitCode != 0 || !v.Valid {
				return &cliutil.TerraformError{Command: "validate", ExitCode: res.ExitCode, Diagnostics: v.Diagnostics, Stderr: string(res.Stderr)}
			}
			return cliutil.WriteResult(cmd, v, nil)
		},
	}
}

// messageOr explains unreadable JSON: terraform's stderr when it printed one
// (e.g. a flag error), else the decode error.
func messageOr(name string, res *runner.Result, err error) string {
	if s := strings.TrimSpace(string(res.Stderr)); s != "" && res.ExitCode != 0 {
		return fmt.Sprintf("terraform %s가 종료 코드 %d로 끝났습니다: %s", name, res.ExitCode, s)
	}
	return err.Error()
}

// fmtResult is the structured fmt result.
type fmtResult struct {
	// Formatted is true when every file was already formatted (check mode) —
	// in write mode, Files lists what was rewritten.
	Formatted bool     `json:"formatted"`
	Written   bool     `json:"written"`
	Files     []string `json:"files"`
}

func newFmtCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fmt [대상…]",
		Short: "포맷 검사 (terraform fmt -check -diff) — --write면 파일을 고쳐 쓴다",
		Long: `포맷을 검사한다(terraform fmt -check -diff). 포맷이 맞지 않는 파일이 있으면 terraform 오류로 끝난다
(--agent면 파일 목록은 message에, diff는 error.output에).

--write를 주면 파일을 고쳐 쓴다(terraform fmt -write=true -list=true). 버전 관리로 되돌릴 수 있어 막지 않는다.
대상은 --dir 기준 파일·디렉터리(생략하면 --dir 자체).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			write, _ := cmd.Flags().GetBool("write")
			var a []string
			if write {
				a = append(a, "-write=true", "-list=true")
			} else {
				a = append(a, "-check", "-diff")
			}
			if v, _ := cmd.Flags().GetBool("recursive"); v {
				a = append(a, "-recursive")
			}
			spec := runner.Spec{Sub: []string{"fmt"}, Args: append(a, args...)}

			r, err := cliutil.Runner(cmd)
			if err != nil {
				return err
			}
			if !cliutil.Structured(cmd) {
				res, err := stream(cmd, r, spec)
				if err != nil && !write && res != nil && res.ExitCode == 3 {
					return &cliutil.TerraformError{Command: "fmt", ExitCode: 3, Message: "포맷이 맞지 않는 파일이 있습니다 — terraform-cli fmt --write로 고칠 수 있습니다"}
				}
				return err
			}
			res, err := r.Capture(cmd.Context(), spec)
			if err != nil {
				return err
			}
			if write {
				if res.ExitCode != 0 {
					return &cliutil.TerraformError{Command: "fmt", ExitCode: res.ExitCode, Stderr: string(res.Stderr)}
				}
				return cliutil.WriteResult(cmd, fmtResult{Formatted: true, Written: true, Files: tfjson.Lines(res.Stdout)}, nil)
			}
			files := diffFiles(res.Stdout)
			switch {
			case res.ExitCode == 0:
				return cliutil.WriteResult(cmd, fmtResult{Formatted: true, Files: files}, nil)
			case res.ExitCode == 3 && len(files) > 0:
				return &cliutil.TerraformError{
					Command: "fmt", ExitCode: 3, Output: string(res.Stdout),
					Message: fmt.Sprintf("포맷이 맞지 않는 파일 %d개: %s — terraform-cli fmt --write로 고칠 수 있습니다", len(files), strings.Join(files, ", ")),
				}
			}
			return &cliutil.TerraformError{Command: "fmt", ExitCode: res.ExitCode, Stderr: string(res.Stderr)}
		},
	}
	cmd.Flags().Bool("write", false, "포맷이 맞지 않는 파일을 고쳐 쓴다 (-write=true)")
	cmd.Flags().Bool("recursive", false, "하위 디렉터리까지 (-recursive)")
	return cmd
}

// diffFiles picks the file names out of fmt -check -diff output: each file
// name line is followed by its "--- old/<file>" diff header.
func diffFiles(out []byte) []string {
	lines := tfjson.Lines(out)
	files := []string{}
	for i, l := range lines {
		if i+1 < len(lines) && strings.HasPrefix(lines[i+1], "--- old/") {
			files = append(files, l)
		}
	}
	return files
}

func newProvidersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "providers",
		Short: "설정·상태가 쓰는 공급자 트리 (terraform providers)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runText(cmd, runner.Spec{Sub: []string{"providers"}}, nil)
		},
	}
}

func newGraphCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "graph",
		Short: "의존 그래프를 DOT으로 (terraform graph)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var a []string
			if t, _ := cmd.Flags().GetString("type"); t != "" {
				a = append(a, "-type="+t)
			}
			if p, _ := cmd.Flags().GetString("plan"); p != "" {
				a = append(a, "-plan="+p)
			}
			return runText(cmd, runner.Spec{Sub: []string{"graph"}, Args: a}, nil)
		},
	}
	cmd.Flags().String("type", "", "그래프 종류: plan·plan-refresh-only·plan-destroy·apply (-type)")
	cmd.Flags().String("plan", "", "저장한 계획 파일의 그래프 (-plan, --dir 기준 경로)")
	return cmd
}
