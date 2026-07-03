// @author Seok Kyun. Choi.
// @since 2026-07-03
package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// path returns ~/.gitlab-cli/cache.json, mirroring
// internal/config.DefaultPath(). Returns "" if the home directory cannot
// be determined — callers treat that the same as any other cache miss.
func path() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".gitlab-cli", "cache.json")
}

// load reads the cache file, always returning a usable *cacheFile. A
// missing file, unreadable file, or malformed JSON all resolve to an
// empty cache rather than an error — the cache is a pure optimization and
// corruption must never surface to the caller.
func load() *cacheFile {
	empty := &cacheFile{Version: 1, Hosts: map[string]hostCache{}}

	p := path()
	if p == "" {
		return empty
	}

	data, err := os.ReadFile(p)
	if err != nil {
		return empty
	}

	var c cacheFile
	if err := json.Unmarshal(data, &c); err != nil {
		return empty
	}
	if c.Hosts == nil {
		c.Hosts = map[string]hostCache{}
	}
	return &c
}

// save writes c to the cache file. Any failure (missing home directory,
// directory creation, marshal, write, rename) is silently ignored.
func save(c *cacheFile) {
	p := path()
	if p == "" {
		return
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return
	}

	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return
	}

	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, p)
}
