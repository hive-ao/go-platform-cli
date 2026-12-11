// @author Seok Kyun. Choi.
// @since 2026-12-11
package cliutil

import (
	"fmt"
	"strconv"
	"strings"
)

// CheckBelongs verifies that a comment's parent URL (issue_url / pull_request_url from the
// GitHub API, e.g. ".../repos/o/r/issues/7") points at parentNumber. GitHub's comment delete
// endpoints take only the comment id, so without this check a wrong <number> still deletes
// the comment. A missing or unparsable URL fails closed.
func CheckBelongs(kind string, parentNumber int, commentID int64, parentURL string) error {
	i := strings.LastIndex(parentURL, "/")
	if i < 0 {
		return fmt.Errorf("댓글 %d의 소속을 확인할 수 없어 삭제하지 않습니다", commentID)
	}
	got, err := strconv.Atoi(parentURL[i+1:])
	if err != nil {
		return fmt.Errorf("댓글 %d의 소속을 확인할 수 없어 삭제하지 않습니다", commentID)
	}
	if got != parentNumber {
		return fmt.Errorf("댓글 %d는 %s #%d 소속이 아니라 #%d 소속입니다 — 삭제하지 않습니다", commentID, kind, parentNumber, got)
	}
	return nil
}
