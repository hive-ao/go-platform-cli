// @author Seok Kyun. Choi.
// @since 2026-07-26
package post

import "github.com/hive-ao/go-integrations-sdk/pkg/dooray"

func memberInputs(ids []string) []dooray.PostUserInput {
	users := make([]dooray.PostUserInput, len(ids))
	for i, id := range ids {
		users[i] = dooray.PostUserInput{Type: "member", OrganizationMemberID: id}
	}
	return users
}
