// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ResolveUserID looks up a GitLab user by exact username and returns its
// numeric ID, which several APIs (assignee, reviewer) require instead of
// the username.
func ResolveUserID(client *gitlab.Client, username string) (int, error) {
	users, _, err := client.Users.ListUsers(&gitlab.ListUsersOptions{Username: gitlab.Ptr(username)})
	if err != nil {
		return 0, fmt.Errorf("사용자를 조회할 수 없습니다 (%s): %w", username, err)
	}
	if len(users) == 0 {
		return 0, fmt.Errorf("사용자를 찾을 수 없습니다: %s", username)
	}
	return users[0].ID, nil
}
