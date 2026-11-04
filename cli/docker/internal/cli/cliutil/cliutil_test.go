// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"errors"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/hive-ao/go-platform-cli/cli/docker/internal/runner"
)

func TestResolveAgentMode(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{[]string{"ps", "--agent"}, true},
		{[]string{"run", "-e", "A=1", "--agent", "alpine"}, true},
		{[]string{"exec", "web", "--", "echo", "--agent"}, false},
		{[]string{"ps"}, false},
	}
	for _, c := range cases {
		if got := ResolveAgentMode(c.args); got != c.want {
			t.Errorf("%v: %v, want %v", c.args, got, c.want)
		}
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		err  error
		code string
		exit int
	}{
		{&guard.NotAllowedError{Bin: BinName, Op: "rm"}, CodeNotAllowed, 2},
		{&guardFileError{err: errors.New("broken")}, CodeNotAllowed, 2},
		{&runner.Error{Kind: runner.KindDaemon}, CodeDaemon, 6},
		{&runner.Error{Kind: runner.KindNotFound}, CodeNotFound, 4},
		{&runner.Error{Kind: runner.KindDocker, ExitCode: 1}, CodeDocker, 1},
		{Usagef("x"), CodeUsage, 3},
		{errors.New("unknown flag: --x"), CodeUsage, 3},
	}
	for _, c := range cases {
		if code, exit := ErrorCode(c.err), ExitCode(c.err); code != c.code || exit != c.exit {
			t.Errorf("%T: %s/%d, want %s/%d", c.err, code, exit, c.code, c.exit)
		}
	}
}
