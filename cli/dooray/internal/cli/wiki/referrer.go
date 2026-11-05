// @author Seok Kyun. Choi.
// @since 2026-11-05
package wiki

import (
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
)

const referrerUsage = "참조자 organizationMemberId 또는 이메일 (반복 지정 가능)"

// referrersFromFlags returns the resolved --referrer member IDs and whether
// the flag was given at all. Callers that replace a list (update) must treat
// "not given" differently from "given but empty".
func referrersFromFlags(flags *pflag.FlagSet, c cliutil.MemberSearcher) (ids []string, given bool, err error) {
	if !flags.Changed("referrer") {
		return nil, false, nil
	}
	values, err := flags.GetStringSlice("referrer")
	if err != nil {
		return nil, true, err
	}
	ids, err = cliutil.ResolveMemberIDs(c, values)
	return ids, true, err
}
