// @author Seok Kyun. Choi.
// @since 2026-07-26
package post

import "github.com/hive-ao/go-integrations-sdk/pkg/dooray"

// subjectUsage describes --subject.
const subjectUsage = "제목 — 주면 이 값이 제목이고 md 파일 내용은 손대지 않고 그대로 본문이 된다(첫 # 제목 줄을 제목으로 뽑지 않음). 생략하면 첫 # 제목 줄"

func memberInputs(ids []string) []dooray.PostUserInput {
	users := make([]dooray.PostUserInput, len(ids))
	for i, id := range ids {
		users[i] = dooray.PostUserInput{Type: "member", OrganizationMemberID: id}
	}
	return users
}
