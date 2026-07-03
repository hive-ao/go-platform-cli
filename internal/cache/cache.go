// @author Seok Kyun. Choi.
// @since 2026-07-03
package cache

import "time"

const ttl = 24 * time.Hour

type entry struct {
	ID       int       `json:"id"`
	CachedAt time.Time `json:"cached_at"`
}

type hostCache struct {
	Users  map[string]entry `json:"users"`
	Groups map[string]entry `json:"groups"`
}

type cacheFile struct {
	Version int                  `json:"version"`
	Hosts   map[string]hostCache `json:"hosts"`
}

// GetUser returns the cached numeric ID for username on host, if present
// and not older than the TTL.
func GetUser(host, username string) (int, bool) {
	return lookup(load().Hosts[host].Users, username)
}

// SetUser caches the numeric ID for username on host. Best-effort: any
// failure to persist is silently ignored, since caching is a pure
// optimization and must never cause a command to fail.
func SetUser(host, username string, id int) {
	store(host, username, id, false)
}

// GetGroup returns the cached numeric ID for groupPath on host, if present
// and not older than the TTL.
func GetGroup(host, groupPath string) (int, bool) {
	return lookup(load().Hosts[host].Groups, groupPath)
}

// SetGroup caches the numeric ID for groupPath on host. Best-effort, like
// SetUser.
func SetGroup(host, groupPath string, id int) {
	store(host, groupPath, id, true)
}

func lookup(m map[string]entry, key string) (int, bool) {
	e, ok := m[key]
	if !ok || time.Since(e.CachedAt) >= ttl {
		return 0, false
	}
	return e.ID, true
}

func store(host, key string, id int, isGroup bool) {
	c := load()

	h, ok := c.Hosts[host]
	if !ok {
		h = hostCache{}
	}
	if isGroup {
		if h.Groups == nil {
			h.Groups = map[string]entry{}
		}
		h.Groups[key] = entry{ID: id, CachedAt: time.Now()}
	} else {
		if h.Users == nil {
			h.Users = map[string]entry{}
		}
		h.Users[key] = entry{ID: id, CachedAt: time.Now()}
	}
	c.Hosts[host] = h

	save(c)
}
