// @author Seok Kyun. Choi.
// @since 2026-11-05
package cliutil

import (
	"regexp"

	api "github.com/hive-ao/go-integrations-sdk/pkg/slack"
)

var mentionPattern = regexp.MustCompile(`<@([UW][A-Z0-9]+)(?:\|[^>]*)?>`)

type userGetter interface {
	GetUser(id string) (*api.User, error)
}

// NameCache resolves user IDs to display names, calling users.info once per
// distinct ID within a run. A failed lookup falls back to the ID itself so
// a missing users:read scope never breaks reading messages.
type NameCache struct {
	client userGetter
	names  map[string]string
}

// NewNameCache returns an empty cache backed by client.
func NewNameCache(client userGetter) *NameCache {
	return &NameCache{client: client, names: map[string]string{}}
}

// Name returns the real name (or handle) of id, or id when unknown.
func (c *NameCache) Name(id string) string {
	if id == "" {
		return ""
	}
	if n, ok := c.names[id]; ok {
		return n
	}
	n := id
	if u, err := c.client.GetUser(id); err == nil {
		if u.RealName != "" {
			n = u.RealName
		} else if u.Name != "" {
			n = u.Name
		}
	}
	c.names[id] = n
	return n
}

// ReplaceMentions rewrites <@U123> mentions in text as @name.
func (c *NameCache) ReplaceMentions(text string) string {
	return mentionPattern.ReplaceAllStringFunc(text, func(m string) string {
		return "@" + c.Name(mentionPattern.FindStringSubmatch(m)[1])
	})
}
