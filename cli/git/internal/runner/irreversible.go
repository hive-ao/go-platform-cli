package runner

import "strings"

// IrreversibleOp names the git operation in args that cannot be undone, as
// the command path pkg/guard checks against the allow file — or "" when args
// are safe. These stay closed on every branch unless a person allowed them for
// git-cli in ~/.config/hive-cli/allow.yaml; protected branches are refused
// on top of that (blockedByPushGuard/blockedByLocalGuard).
func IrreversibleOp(args []string) (op, reason string) {
	switch {
	case len(args) > 0 && args[0] == "push" && isDeletePush(args):
		return "push --delete", "원격 브랜치·태그가 사라진다"
	case isForceOrDeletePush(args):
		return "push --force", "원격 이력을 덮어써 다른 사람의 커밋이 사라질 수 있다"
	case isResetHard(args):
		return "reset --hard", "커밋하지 않은 변경이 사라진다"
	case isForceClean(args):
		return "clean --force", "추적하지 않는 파일이 사라진다"
	case isForceBranchDelete(args):
		return "branch --delete --force", "병합하지 않은 브랜치와 그 커밋이 사라진다"
	}
	return "", ""
}

// isDeletePush reports a push that deletes remote refs: --delete/-d or a
// ":dst" refspec.
func isDeletePush(args []string) bool {
	for _, a := range args[1:] {
		if a == "--delete" || a == "-d" || (strings.HasPrefix(a, ":") && len(a) > 1) {
			return true
		}
	}
	return false
}
