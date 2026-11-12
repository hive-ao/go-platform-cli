package apicmd

import (
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

func TestFlags(t *testing.T) {
	cmd := NewCommand()
	for _, n := range []string{"method", "field", "input"} {
		if cmd.Flags().Lookup(n) == nil {
			t.Errorf("flag %s missing", n)
		}
	}
	if cmd.Flags().ShorthandLookup("X") == nil || cmd.Flags().ShorthandLookup("f") == nil {
		t.Error("-X/-f missing")
	}
}

func TestPolicyMethods(t *testing.T) {
	defer guard.SetPathForTest(t.TempDir() + "/none.yaml")()
	for _, m := range []string{"GET", "HEAD"} {
		if err := policy.Check(&rawapi.Request{Method: m, Path: "x"}); err != nil {
			t.Errorf("%s: %v", m, err)
		}
	}
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		err := policy.Check(&rawapi.Request{Method: m, Path: "x"})
		if err == nil || !rawapi.IsBlocked(err) {
			t.Errorf("%s: want blocked, got %v", m, err)
		}
	}
}
