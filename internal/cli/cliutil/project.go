// @author Seok Kyun. Choi.
// @since 2026-07-02
package cliutil

import (
	"fmt"
	"os"

	"github.com/spf13/pflag"
)

// ProjectPath resolves the target GitLab project ("org/repo") from the
// --project flag, falling back to the GITLAB_CLI_PROJECT environment
// variable. Unlike connection settings, the target project is never read
// from config.yaml (see docs/design.md).
func ProjectPath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if p, _ := flags.GetString("project"); p != "" {
			return p, nil
		}
	}
	if p := os.Getenv("GITLAB_CLI_PROJECT"); p != "" {
		return p, nil
	}
	return "", fmt.Errorf("대상 프로젝트를 지정해야 합니다 (--project 플래그 또는 GITLAB_CLI_PROJECT 환경변수)")
}
