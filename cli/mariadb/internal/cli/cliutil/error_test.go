// @author Seok Kyun. Choi.
// @since 2026-10-22
package cliutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/mariadb"

	"github.com/hive-ao/go-platform-cli/cli/mariadb/internal/config"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code string
		exit int
	}{
		{"가드 거절", mariadb.CheckStatement("DROP TABLE t"), CodeBlocked, 2},
		{"설정 누락", &config.MissingError{Message: "x"}, CodeConfig, 1},
		{"접속 실패", &ConnectError{Err: &mariadb.APIError{Op: "ping", Err: errors.New("refused")}}, CodeNetwork, 6},
		{"실행 거절", &mariadb.APIError{Op: "query", Err: errors.New("syntax")}, CodeQuery, 1},
		{"그 밖", fmt.Errorf("unknown flag"), CodeUsage, 1},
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

func TestPrintAgentError(t *testing.T) {
	var buf bytes.Buffer
	PrintAgentError(&buf, mariadb.CheckStatement("DELETE FROM t"))
	var env struct {
		Status string `json:"status"`
		Error  struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Status != "error" || env.Error.Code != "blocked" || env.Error.Message == "" {
		t.Errorf("envelope = %+v", env)
	}
}
