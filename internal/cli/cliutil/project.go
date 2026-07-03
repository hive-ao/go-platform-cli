// @author Seok Kyun. Choi.
// @since 2026-07-03
package cliutil

import (
	"fmt"
	"os"

	"github.com/spf13/pflag"
)

// ProjectCode resolves the target Dooray project code from the --project
// flag, falling back to the DOORAY_CLI_PROJECT environment variable. The
// target project is never read from config.yaml, matching the connection
// settings (host/token) vs. per-run target distinction documented in
// docs/design.md.
func ProjectCode(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if p, _ := flags.GetString("project"); p != "" {
			return p, nil
		}
	}
	if p := os.Getenv("DOORAY_CLI_PROJECT"); p != "" {
		return p, nil
	}
	return "", fmt.Errorf("대상 프로젝트를 지정해야 합니다 (--project 플래그 또는 DOORAY_CLI_PROJECT 환경변수)")
}
