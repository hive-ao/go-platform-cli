// @author Seok Kyun. Choi.
// @since 2026-07-03
package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ProjectEntry holds cached Dooray project identifiers for one project code.
type ProjectEntry struct {
	ID             string `json:"id"`
	WikiID         string `json:"wikiId,omitempty"`
	DriveID        string `json:"driveId,omitempty"`
	WikiHomePageID string `json:"wikiHomePageId,omitempty"`
	CachedAt       string `json:"cachedAt"`
}

// WebEntry holds the company web address found for one tenant. An empty URL
// records that none could be found, so it is not looked up again until the
// entry expires.
type WebEntry struct {
	URL      string `json:"url"`
	CachedAt string `json:"cachedAt"`
}

// Cache is an ephemeral, TTL-bound store of Dooray API lookups, distinct
// from internal/registry (a permanent, user-created ledger of what was
// registered). Cache entries expire and are safe to delete or overwrite at
// any time — this exists purely to avoid redundant API calls, never as a
// source of truth.
type Cache struct {
	Version  int                      `json:"version"`
	Projects map[string]*ProjectEntry `json:"projects"`
	Webs     map[string]*WebEntry     `json:"webs,omitempty"`
}

// DefaultPath returns the default cache file path (~/.config/dooray-cli/cache.json).
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home dir: %w", err)
	}
	return filepath.Join(home, ".config", "dooray-cli", "cache.json"), nil
}

// ResolvePath returns the effective cache path.
// Priority: flagVal > cfgVal > DefaultPath().
func ResolvePath(flagVal, cfgVal string) (string, error) {
	if flagVal != "" {
		return flagVal, nil
	}
	if cfgVal != "" {
		return cfgVal, nil
	}
	return DefaultPath()
}

// New returns an empty Cache.
func New() *Cache {
	return &Cache{Version: 1, Projects: make(map[string]*ProjectEntry)}
}

// Load reads the cache from path. Unlike registry.Load, any read/parse
// failure (missing file, corrupt JSON) returns an empty Cache rather than
// an error — a broken cache must never fail the command that consults it,
// it just falls back to an API lookup.
func Load(path string) *Cache {
	data, err := os.ReadFile(path)
	if err != nil {
		return New()
	}
	c := New()
	if err := json.Unmarshal(data, c); err != nil {
		return New()
	}
	if c.Projects == nil {
		c.Projects = make(map[string]*ProjectEntry)
	}
	return c
}

// Save writes the cache to path with indented JSON. Creates parent
// directories if they do not exist.
func (c *Cache) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal cache: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write cache %s: %w", path, err)
	}
	return nil
}

// Project returns the cached entry for code if present and not older than
// ttl, or nil otherwise (missing entry, unparsable timestamp, or expired).
func (c *Cache) Project(code string, ttl time.Duration) *ProjectEntry {
	entry, ok := c.Projects[code]
	if !ok {
		return nil
	}
	cachedAt, err := time.Parse(time.RFC3339, entry.CachedAt)
	if err != nil || time.Since(cachedAt) > ttl {
		return nil
	}
	return entry
}

// SetProject creates or updates the cached entry for code and refreshes
// CachedAt. Empty arguments leave the previously cached value for that
// field untouched — resolving id/wikiId does not clear an already-cached
// wikiHomePageId, and vice versa.
func (c *Cache) SetProject(code, id, wikiID, driveID, wikiHomePageID string) {
	entry, ok := c.Projects[code]
	if !ok {
		entry = &ProjectEntry{}
		c.Projects[code] = entry
	}
	if id != "" {
		entry.ID = id
	}
	if wikiID != "" {
		entry.WikiID = wikiID
	}
	if driveID != "" {
		entry.DriveID = driveID
	}
	if wikiHomePageID != "" {
		entry.WikiHomePageID = wikiHomePageID
	}
	entry.CachedAt = time.Now().Format(time.RFC3339)
}

// Web returns the cached web address entry for tenant if present and not
// older than ttl, or nil otherwise.
func (c *Cache) Web(tenant string, ttl time.Duration) *WebEntry {
	entry, ok := c.Webs[tenant]
	if !ok || entry == nil {
		return nil
	}
	cachedAt, err := time.Parse(time.RFC3339, entry.CachedAt)
	if err != nil || time.Since(cachedAt) > ttl {
		return nil
	}
	return entry
}

// SetWeb records the web address of tenant; url "" records "not found".
func (c *Cache) SetWeb(tenant, url string) {
	if c.Webs == nil {
		c.Webs = make(map[string]*WebEntry)
	}
	c.Webs[tenant] = &WebEntry{URL: url, CachedAt: time.Now().Format(time.RFC3339)}
}

// Clear removes all cached entries.
func (c *Cache) Clear() {
	c.Projects = make(map[string]*ProjectEntry)
	c.Webs = nil
}
