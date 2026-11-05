// @author Seok Kyun. Choi.
// @since 2026-11-05
package wiki

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

type stubSearcher struct{ members []dooray.Member }

func (s stubSearcher) SearchMembers(dooray.SearchMembersOptions) ([]dooray.Member, error) {
	return s.members, nil
}

func parse(t *testing.T, args ...string) *cobra.Command {
	t.Helper()
	cmd := newUpdateCmd()
	if err := cmd.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	return cmd
}

func TestReferrersFromFlags(t *testing.T) {
	s := stubSearcher{members: []dooray.Member{{OrganizationMemberID: "m-mail"}}}

	t.Run("omitted flag is not given", func(t *testing.T) {
		ids, given, err := referrersFromFlags(parse(t).Flags(), s)
		if err != nil || given || ids != nil {
			t.Errorf("ids=%v given=%v err=%v", ids, given, err)
		}
	})

	t.Run("id and email, repeated and comma separated", func(t *testing.T) {
		cmd := parse(t, "--referrer", "m-1", "--referrer", "a@x.com,m-2")
		ids, given, err := referrersFromFlags(cmd.Flags(), s)
		if err != nil || !given {
			t.Fatalf("given=%v err=%v", given, err)
		}
		if want := []string{"m-1", "m-mail", "m-2"}; !reflect.DeepEqual(ids, want) {
			t.Errorf("ids = %v, want %v", ids, want)
		}
	})

	t.Run("empty value is given and clears", func(t *testing.T) {
		ids, given, err := referrersFromFlags(parse(t, "--referrer", "").Flags(), s)
		if err != nil || !given || len(ids) != 0 {
			t.Errorf("ids=%v given=%v err=%v", ids, given, err)
		}
	})

	t.Run("unresolvable email fails", func(t *testing.T) {
		_, _, err := referrersFromFlags(parse(t, "--referrer", "x@x.com").Flags(), stubSearcher{})
		if err == nil {
			t.Error("want error")
		}
	})
}

func TestCreateAndUpdateHaveReferrerFlag(t *testing.T) {
	if newCreateCmd().Flags().Lookup("referrer") == nil || newUpdateCmd().Flags().Lookup("referrer") == nil {
		t.Error("--referrer flag missing")
	}
}
