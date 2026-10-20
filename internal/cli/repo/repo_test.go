// @author Seok Kyun. Choi.
// @since 2026-10-20
package repo

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-github/v69/github"
	"gopkg.in/yaml.v3"
)

func TestNewRepoResult_Archived(t *testing.T) {
	for _, archived := range []bool{true, false} {
		r := newRepoResult(&github.Repository{Name: github.Ptr("r"), Archived: github.Ptr(archived)})
		if r.Archived != archived {
			t.Errorf("Archived = %v, want %v", r.Archived, archived)
		}
	}
}

func TestRepoResult_ArchivedOutput(t *testing.T) {
	r := newRepoResult(&github.Repository{Name: github.Ptr("r"), Archived: github.Ptr(true)})

	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"archived":true`) {
		t.Errorf("json = %s, want archived:true", b)
	}

	y, err := yaml.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(y), "archived: true") {
		t.Errorf("yaml = %s, want archived: true", y)
	}

	if s := r.String(); !strings.Contains(s, "Archived:       true") {
		t.Errorf("String() = %q, want Archived line", s)
	}
}
