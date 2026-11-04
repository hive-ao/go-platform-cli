// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/sqlite"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code string
		exit int
	}{
		{"가드 거절", sqlite.CheckStatement("ATTACH 'x' AS x"), CodeBlocked, 2},
		{"허용 목록 밖", &guard.NotAllowedError{Bin: BinName, Op: "query DELETE"}, CodeBlocked, 2},
		{"DB 파일 없음", fmt.Errorf("x: %w", &sqlite.NotFoundError{Path: "a.db"}), CodeNotFound, 4},
		{"테이블 없음", &NotFoundError{Message: "x"}, CodeNotFound, 4},
		{"실행 거절", &sqlite.APIError{Op: "query", Err: errors.New("no such table")}, CodeQuery, 1},
		{"제한 시간", context.DeadlineExceeded, CodeQuery, 1},
		{"그 밖", errors.New("unknown flag"), CodeUsage, 1},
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
