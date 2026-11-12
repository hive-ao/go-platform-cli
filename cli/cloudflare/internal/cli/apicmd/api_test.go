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

func TestPolicyBlocksTokenPaths(t *testing.T) {
	for _, p := range []string{
		"accounts/a1/cfd_tunnel/t1/token", "/accounts/a1/warp_connector/c1/token",
		"client/v4/accounts/a1/cfd_tunnel/t1/token", "accounts/a1/cfd_tunnel/t1/token.json",
	} {
		err := policy.Check(&rawapi.Request{Method: "GET", Path: p})
		if err == nil || !rawapi.IsBlocked(err) {
			t.Errorf("%s: want blocked, got %v", p, err)
		}
	}
	if err := policy.Check(&rawapi.Request{Method: "GET", Path: "accounts/a1/cfd_tunnel"}); err != nil {
		t.Errorf("tunnel list: %v", err)
	}
}

func TestEncodedSlashRejected(t *testing.T) {
	cmd := NewCommand()
	cmd.SetArgs([]string{"accounts/a1%2Fcfd_tunnel%2ft1/token"})
	if err := cmd.Execute(); err == nil {
		t.Error("want error for encoded slash")
	}
}
