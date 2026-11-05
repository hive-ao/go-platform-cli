// @author Seok Kyun. Choi.
// @since 2026-11-05
package cliutil

import (
	"fmt"
	"strings"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// MemberSearcher is the part of dooray.Client that ResolveMemberIDs needs.
type MemberSearcher interface {
	SearchMembers(opts dooray.SearchMembersOptions) ([]dooray.Member, error)
}

// ResolveMemberIDs turns user-supplied member references into
// organizationMemberIds, keeping order and dropping duplicates. A value
// containing '@' is an e-mail and is looked up with SearchMembers; anything
// else is taken as an organizationMemberId as is. An e-mail that matches no
// member or more than one member is an error naming the value, so that no
// one other than the intended person is added.
func ResolveMemberIDs(c MemberSearcher, values []string) ([]string, error) {
	ids := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		id := v
		if strings.Contains(v, "@") {
			members, err := c.SearchMembers(dooray.SearchMembersOptions{ExternalEmailAddresses: []string{v}})
			if err != nil {
				return nil, err
			}
			switch len(members) {
			case 0:
				return nil, fmt.Errorf("이메일 %q 에 해당하는 구성원을 찾지 못했습니다", v)
			case 1:
				id = members[0].OrganizationMemberID
			default:
				return nil, fmt.Errorf("이메일 %q 에 해당하는 구성원이 %d명입니다 — organizationMemberId로 지정하세요", v, len(members))
			}
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids, nil
}
