// @author Seok Kyun. Choi.
// @since 2026-07-13
package runner

import (
	"os/exec"
	"strings"
)

// isForceOrDeletePush reports whether a "push" invocation carries a
// force or delete flag, or an inline "+refspec" force marker. Ordinary
// pushes are never inspected further — the protected-branch guard below
// only activates for these.
func isForceOrDeletePush(args []string) bool {
	if len(args) == 0 || args[0] != "push" {
		return false
	}
	for _, a := range args[1:] {
		switch {
		case a == "--force" || a == "-f":
			return true
		case a == "--force-with-lease" || strings.HasPrefix(a, "--force-with-lease="):
			return true
		case a == "--delete" || a == "-d":
			return true
		case strings.HasPrefix(a, "+") && a != "+":
			return true
		}
	}
	return false
}

// pushTargetBranches returns the branch name(s) a force/delete push would
// affect in dir. Only the common, unambiguous invocation shapes are
// parsed: an explicit refspec after the remote name (branch, src:dst,
// :dst, +refspec), or — when no refspec is given at all — the repo's
// current branch. Anything this can't confidently resolve yields no
// target rather than a guess, so the guard only blocks what it's sure
// about; see docs/design.md for the tradeoff.
func pushTargetBranches(dir string, args []string) []string {
	var nonFlags []string
	for _, a := range args[1:] {
		if strings.HasPrefix(a, "-") {
			continue
		}
		nonFlags = append(nonFlags, a)
	}

	// 0 tokens: `git push --force`. 1 token: `git push origin --force`.
	// Neither names a branch, so fall back to the current branch.
	if len(nonFlags) <= 1 {
		if b := currentBranch(dir); b != "" {
			return []string{b}
		}
		return nil
	}

	// nonFlags[0] is the remote name; the rest are refspecs.
	targets := make([]string, 0, len(nonFlags)-1)
	for _, r := range nonFlags[1:] {
		targets = append(targets, targetOfRefspec(r))
	}
	return targets
}

func targetOfRefspec(refspec string) string {
	refspec = strings.TrimPrefix(refspec, "+")
	if i := strings.Index(refspec, ":"); i >= 0 {
		if dst := refspec[i+1:]; dst != "" {
			return dst
		}
		return refspec[:i]
	}
	return refspec
}

func currentBranch(dir string) string {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// blockedByPushGuard reports whether running args in dir would force-push
// or delete one of the protected branches, along with which one.
func blockedByPushGuard(dir string, args []string, protected map[string]bool) (bool, string) {
	if !isForceOrDeletePush(args) {
		return false, ""
	}
	for _, b := range pushTargetBranches(dir, args) {
		if protected[b] {
			return true, b
		}
	}
	return false, ""
}
