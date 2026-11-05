// @author Seok Kyun. Choi.
// @since 2026-11-05
package cliutil

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

type fakeSearcher struct {
	byEmail map[string][]dooray.Member
	err     error
	calls   int
}

func (f *fakeSearcher) SearchMembers(opts dooray.SearchMembersOptions) ([]dooray.Member, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.byEmail[opts.ExternalEmailAddresses[0]], nil
}

func TestResolveMemberIDs(t *testing.T) {
	f := &fakeSearcher{byEmail: map[string][]dooray.Member{
		"a@x.com":    {{OrganizationMemberID: "m-a"}},
		"dup@x.com":  {{OrganizationMemberID: "m1"}, {OrganizationMemberID: "m2"}},
		"none@x.com": nil,
	}}

	t.Run("id passes through, email is looked up, duplicates dropped", func(t *testing.T) {
		got, err := ResolveMemberIDs(f, []string{"m-1", "a@x.com", " m-1 ", "m-a", ""})
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"m-1", "m-a"}; !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("id only never searches", func(t *testing.T) {
		g := &fakeSearcher{}
		if _, err := ResolveMemberIDs(g, []string{"m-1"}); err != nil || g.calls != 0 {
			t.Errorf("err=%v calls=%d", err, g.calls)
		}
	})

	t.Run("email not found", func(t *testing.T) {
		_, err := ResolveMemberIDs(f, []string{"none@x.com"})
		if err == nil || !strings.Contains(err.Error(), "none@x.com") {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("email matches several", func(t *testing.T) {
		_, err := ResolveMemberIDs(f, []string{"dup@x.com"})
		if err == nil || !strings.Contains(err.Error(), "dup@x.com") {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("search error propagates", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := ResolveMemberIDs(&fakeSearcher{err: boom}, []string{"a@x.com"})
		if !errors.Is(err, boom) {
			t.Errorf("err = %v", err)
		}
	})
}
