// @author Seok Kyun. Choi.
// @since 2026-07-12
package cliutil

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/pflag"
)

// ParseOwnerRepo splits the "owner/repo" argument form used by repo view
// and the --repo flag.
func ParseOwnerRepo(s string) (owner, name string, err error) {
	parts := strings.SplitN(s, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("저장소는 owner/repo 형식이어야 합니다: %q", s)
	}
	return parts[0], parts[1], nil
}

// RepoRef resolves the target repository ("owner/repo") from the --repo
// flag, falling back to the GITHUB_CLI_REPO environment variable, and
// splits it into owner/name. Unlike connection settings, the target
// repository is never read from config.yaml (see docs/design.md).
func RepoRef(flags *pflag.FlagSet) (owner, name string, err error) {
	ref := ""
	if flags != nil {
		if r, _ := flags.GetString("repo"); r != "" {
			ref = r
		}
	}
	if ref == "" {
		ref = os.Getenv("GITHUB_CLI_REPO")
	}
	if ref == "" {
		return "", "", fmt.Errorf("대상 저장소를 지정해야 합니다 (--repo 플래그 또는 GITHUB_CLI_REPO 환경변수)")
	}
	return ParseOwnerRepo(ref)
}
