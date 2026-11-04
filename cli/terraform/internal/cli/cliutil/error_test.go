// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/tfjson"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code string
		exit int
	}{
		{"막힘", &guard.NotAllowedError{Bin: BinName, Op: "apply"}, CodeNotAllowed, 3},
		{"허용 목록 읽기 실패", &notAllowed{err: errors.New("broken")}, CodeNotAllowed, 3},
		{"terraform 없음", &runner.NotFoundError{Bin: "terraform"}, CodeNotFound, 4},
		{"terraform 실패", &TerraformError{Command: "plan", ExitCode: 1}, CodeTerraform, 1},
		{"사용법", Usagef("x"), CodeUsage, 2},
		{"cobra 오류", errors.New("unknown flag: --x"), CodeUsage, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ErrorCode(c.err); got != c.code {
				t.Errorf("code = %s, want %s", got, c.code)
			}
			if got := ExitCode(c.err); got != c.exit {
				t.Errorf("exit = %d, want %d", got, c.exit)
			}
		})
	}
}

func TestTerraformErrorMessage(t *testing.T) {
	e := &TerraformError{Command: "plan", ExitCode: 1, Stderr: "ignored", Diagnostics: []tfjson.Diagnostic{
		{Severity: "warning", Summary: "w"},
		{Severity: "error", Summary: "bad", Detail: "why", Filename: "main.tf", Line: 3},
	}}
	if got, want := e.Error(), "terraform plan가 종료 코드 1로 끝났습니다: bad: why (main.tf:3)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	e = &TerraformError{Command: "init", ExitCode: 1, Stderr: "\nError: no backend\n"}
	if got, want := e.Error(), "terraform init가 종료 코드 1로 끝났습니다: Error: no backend"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPrintAgentError(t *testing.T) {
	var buf bytes.Buffer
	PrintAgentError(&buf, &TerraformError{Command: "fmt", ExitCode: 3, Message: "m", Output: "diff"})
	var env struct {
		Status string `json:"status"`
		Error  struct {
			Code     string `json:"code"`
			Message  string `json:"message"`
			ExitCode int    `json:"exit_code"`
			Output   string `json:"output"`
		} `json:"error"`
	}
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Status != "error" || env.Error.Code != "terraform" || env.Error.ExitCode != 3 || env.Error.Output != "diff" || env.Error.Message != "m" {
		t.Errorf("env = %+v", env)
	}
	buf.Reset()
	PrintAgentError(&buf, Usagef("u"))
	if got := buf.String(); got != "{\n  \"status\": \"error\",\n  \"error\": {\n    \"code\": \"usage\",\n    \"message\": \"u\"\n  }\n}\n" {
		t.Errorf("usage 봉투 = %q", got)
	}
}
