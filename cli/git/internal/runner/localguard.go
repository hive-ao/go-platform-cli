// @author Seok Kyun. Choi.
// @since 2026-07-13
package runner

import "strings"

// isResetHard reports whether args is `git reset --hard`.
func isResetHard(args []string) bool {
	if len(args) == 0 || args[0] != "reset" {
		return false
	}
	for _, a := range args[1:] {
		if a == "--hard" {
			return true
		}
	}
	return false
}

// isForceClean reports whether args is `git clean` with a force flag
// (-f, --force, or a combined short flag containing 'f' such as -fd/-fdx).
// Plain `git clean` without a force flag is not inspected further — git's
// own clean.requireForce (default true) already refuses it.
func isForceClean(args []string) bool {
	if len(args) == 0 || args[0] != "clean" {
		return false
	}
	for _, a := range args[1:] {
		switch {
		case a == "--force":
			return true
		case strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.Contains(a, "f"):
			return true
		}
	}
	return false
}

// isForceBranchDelete reports whether args is `git branch -D <name>...`
// (or the equivalent --delete --force). Plain `-d`/`--delete` (no force) is
// not inspected further — git itself refuses to delete an unmerged branch.
func isForceBranchDelete(args []string) bool {
	if len(args) == 0 || args[0] != "branch" {
		return false
	}
	hasDelete := false
	hasForce := false
	for _, a := range args[1:] {
		switch {
		case a == "-D":
			return true
		case a == "--delete":
			hasDelete = true
		case a == "--force" || a == "-f":
			hasForce = true
		}
	}
	return hasDelete && hasForce
}

// branchDeleteTargets returns the non-flag arguments of a `branch -D ...`
// invocation — the branch names to be deleted.
func branchDeleteTargets(args []string) []string {
	var targets []string
	for _, a := range args[1:] {
		if !strings.HasPrefix(a, "-") {
			targets = append(targets, a)
		}
	}
	return targets
}

// blockedByLocalGuard reports whether running args in dir would perform a
// dangerous local operation against a protected branch, along with which
// branch. reset --hard/clean -f check dir's current branch (neither command
// takes a branch argument); branch -D checks the branch names given as
// arguments instead, since git already refuses to delete the branch
// currently checked out in dir.
func blockedByLocalGuard(dir string, args []string, protected map[string]bool) (bool, string) {
	switch {
	case isResetHard(args), isForceClean(args):
		if b := currentBranch(dir); protected[b] {
			return true, b
		}
		return false, ""
	case isForceBranchDelete(args):
		for _, b := range branchDeleteTargets(args) {
			if protected[b] {
				return true, b
			}
		}
		return false, ""
	}
	return false, ""
}
