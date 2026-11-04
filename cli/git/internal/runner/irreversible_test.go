package runner

import "testing"

func TestIrreversibleOp(t *testing.T) {
	cases := []struct {
		args []string
		op   string
	}{
		{[]string{"status"}, ""},
		{[]string{"push"}, ""},
		{[]string{"push", "origin", "main"}, ""},
		{[]string{"push", "--force", "origin", "main"}, "push --force"},
		{[]string{"push", "origin", "+main"}, "push --force"},
		{[]string{"push", "--force-with-lease"}, "push --force"},
		{[]string{"push", "origin", "--delete", "old"}, "push --delete"},
		{[]string{"push", "origin", ":old"}, "push --delete"},
		{[]string{"reset", "--hard", "HEAD~1"}, "reset --hard"},
		{[]string{"reset", "--soft", "HEAD~1"}, ""},
		{[]string{"clean", "-fd"}, "clean --force"},
		{[]string{"clean", "-n"}, ""},
		{[]string{"branch", "-D", "x"}, "branch --delete --force"},
		{[]string{"branch", "-d", "x"}, ""},
	}
	for _, c := range cases {
		if op, _ := IrreversibleOp(c.args); op != c.op {
			t.Errorf("%v: got %q want %q", c.args, op, c.op)
		}
	}
}
