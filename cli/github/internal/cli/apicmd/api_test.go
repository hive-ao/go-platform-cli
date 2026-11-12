package apicmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestExpand(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("repo", "o/r", "")
	got, err := expand(cmd, "/repos/{owner}/{repo}/commits")
	if err != nil || got != "/repos/o/r/commits" {
		t.Fatalf("got %q %v", got, err)
	}
	if p := setPage("repos/o/r/commits?per_page=100", 3); !strings.Contains(p, "page=3") || !strings.Contains(p, "per_page=100") {
		t.Errorf("setPage: %q", p)
	}
}

func TestFlags(t *testing.T) {
	cmd := NewCommand()
	for _, n := range []string{"method", "field", "input", "paginate"} {
		if cmd.Flags().Lookup(n) == nil {
			t.Errorf("flag %s missing", n)
		}
	}
	if cmd.Flags().ShorthandLookup("X") == nil || cmd.Flags().ShorthandLookup("f") == nil {
		t.Error("-X/-f missing")
	}
}
