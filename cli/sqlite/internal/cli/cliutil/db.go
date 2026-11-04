// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"context"
	"errors"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/sqlite"
)

// AddDBFlags adds --db (required) and --timeout to cmd.
func AddDBFlags(cmd *cobra.Command) {
	cmd.Flags().String("db", "", "SQLite DB 파일 경로 (필수)")
	cmd.Flags().Duration("timeout", sqlite.DefaultTimeout, "열기·실행 제한 시간 (다른 프로세스가 잠근 동안 기다리는 시간 포함)")
	_ = cmd.MarkFlagRequired("db")
}

// Config reads --db and --timeout into a sqlite.Config.
func Config(cmd *cobra.Command) (sqlite.Config, error) {
	path, _ := cmd.Flags().GetString("db")
	if strings.TrimSpace(path) == "" {
		return sqlite.Config{}, errors.New("--db가 비었습니다")
	}
	timeout, _ := cmd.Flags().GetDuration("timeout")
	if timeout <= 0 {
		return sqlite.Config{}, errors.New("--timeout은 0보다 커야 합니다")
	}
	return sqlite.Config{Path: path, Timeout: timeout}, nil
}

// Context returns cmd's context, or Background when it has none.
func Context(cmd *cobra.Command) context.Context {
	if ctx := cmd.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}
