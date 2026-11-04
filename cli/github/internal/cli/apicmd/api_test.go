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
	if err != nil || got != "repos/o/r/commits" {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := expand(cmd, "https://api.github.com/x"); err == nil {
		t.Error("full URL must be rejected")
	}
	if p := setPage("repos/o/r/commits?per_page=100", 3); !strings.Contains(p, "page=3") || !strings.Contains(p, "per_page=100") {
		t.Errorf("setPage: %q", p)
	}
}

func TestOnlyGET(t *testing.T) {
	cmd := NewCommand()
	if cmd.Flags().Lookup("method") != nil || cmd.Flags().Lookup("X") != nil {
		t.Fatal("api must not expose a method flag")
	}
}
