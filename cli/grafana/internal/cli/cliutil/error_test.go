// @author Seok Kyun. Choi.
// @since 2026-10-10
package cliutil

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
	"github.com/spf13/pflag"
)

func TestMissingConfigIsConfigError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GRAFANA_CLI_HOST", "")
	t.Setenv("GRAFANA_CLI_TOKEN", "")

	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("host", "", "")
	fs.String("token", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")

	_, err := config.LoadRequired(fs)
	if err == nil {
		t.Fatal("설정이 없는데 오류가 없다")
	}
	if !strings.Contains(err.Error(), "GRAFANA_CLI_HOST") {
		t.Errorf("메시지에 지정 방법이 없다: %v", err)
	}
	if got := ExitCode(err); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}

	var buf bytes.Buffer
	PrintAgentError(&buf, err)
	var env struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Error.Code != 400 || !strings.Contains(env.Error.Message, "주소") {
		t.Errorf("envelope = %+v", env.Error)
	}

	t.Setenv("GRAFANA_CLI_HOST", "http://x")
	if _, err := config.LoadRequired(fs); err == nil || !strings.Contains(err.Error(), "토큰") {
		t.Errorf("토큰 누락 오류 아님: %v", err)
	}
}

func TestUnknownProfileIsConfigError(t *testing.T) {
	err := error(&config.ProfileError{Name: "nope", Available: []string{"ops"}})
	if got := ExitCode(err); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}
	var buf bytes.Buffer
	PrintAgentError(&buf, err)
	var env struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Error.Code != 400 || !strings.Contains(env.Error.Message, "nope") {
		t.Errorf("envelope = %+v", env.Error)
	}
}
