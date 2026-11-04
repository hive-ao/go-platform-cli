// @author Seok Kyun. Choi.
// @since 2026-06-29
package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// TaskEntry holds the registered Dooray task information for a file.
type TaskEntry struct {
	PostID       string `json:"postId"`
	RegisteredAt string `json:"registeredAt"`
}

// WikiEntry holds the registered Dooray wiki page information for a file.
type WikiEntry struct {
	WikiID       string `json:"wikiId"`
	PageID       string `json:"pageId"`
	RegisteredAt string `json:"registeredAt"`
}

// DefaultPath returns the default registry file path (~/.config/dooray-cli/registry.json).
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home dir: %w", err)
	}
	return filepath.Join(home, ".config", "dooray-cli", "registry.json"), nil
}

// ResolvePath returns the effective registry path.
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

// Registry maps project:file keys to task/wiki entries.
type Registry struct {
	Tasks map[string]*TaskEntry `json:"tasks"`
	Wikis map[string]*WikiEntry `json:"wikis"`
}

// Load reads the registry from path.
// Returns an empty registry if the file does not exist.
func Load(path string) (*Registry, error) {
	r := &Registry{
		Tasks: make(map[string]*TaskEntry),
		Wikis: make(map[string]*WikiEntry),
	}
	data, err := os.ReadFile(path)
	if err != nil && os.IsNotExist(err) {
		return r, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read registry %s: %w", path, err)
	}
	if err := json.Unmarshal(data, r); err != nil {
		return nil, fmt.Errorf("parse registry: %w", err)
	}
	if r.Tasks == nil {
		r.Tasks = make(map[string]*TaskEntry)
	}
	if r.Wikis == nil {
		r.Wikis = make(map[string]*WikiEntry)
	}
	return r, nil
}

// Save writes the registry to path with indented JSON.
// Creates parent directories if they do not exist.
func (r *Registry) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal registry: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write registry %s: %w", path, err)
	}
	return nil
}

func key(project, file string) string {
	return project + ":" + file
}

func now() string {
	return time.Now().Format(time.RFC3339)
}

// FindTask returns the task entry for the given project and file, or nil if not found.
func (r *Registry) FindTask(project, file string) *TaskEntry {
	return r.Tasks[key(project, file)]
}

// SetTask creates or updates the task entry for the given project and file.
func (r *Registry) SetTask(project, file, postID string) {
	r.Tasks[key(project, file)] = &TaskEntry{
		PostID:       postID,
		RegisteredAt: now(),
	}
}

// FindWiki returns the wiki entry for the given project and file, or nil if not found.
func (r *Registry) FindWiki(project, file string) *WikiEntry {
	return r.Wikis[key(project, file)]
}

// SetWiki creates or updates the wiki entry for the given project and file.
func (r *Registry) SetWiki(project, file, wikiID, pageID string) {
	r.Wikis[key(project, file)] = &WikiEntry{
		WikiID:       wikiID,
		PageID:       pageID,
		RegisteredAt: now(),
	}
}
