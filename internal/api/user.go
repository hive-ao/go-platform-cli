// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"

	"github.com/xanzy/go-gitlab"

	"go-gitlab-cli/internal/cache"
)

// ResolveUserID looks up a GitLab user by exact username and returns its
// numeric ID, which several APIs (assignee, reviewer) require instead of
// the username. Results are cached locally (see internal/cache) since this
// mapping almost never changes.
func ResolveUserID(client *gitlab.Client, username string) (int, error) {
	host := client.BaseURL().Host
	if id, ok := cache.GetUser(host, username); ok {
		return id, nil
	}

	users, _, err := client.Users.ListUsers(&gitlab.ListUsersOptions{Username: gitlab.Ptr(username)})
	if err != nil {
		return 0, fmt.Errorf("사용자를 조회할 수 없습니다 (%s): %w", username, err)
	}
	if len(users) == 0 {
		return 0, fmt.Errorf("사용자를 찾을 수 없습니다: %s", username)
	}

	cache.SetUser(host, username, users[0].ID)
	return users[0].ID, nil
}
