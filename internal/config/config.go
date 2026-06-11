// @author Seok Kyun. Choi.
// @since 2026-06-07
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Group is a normalized, ready-to-use set of projects sharing
// base_url, workspace, and disable_push.
type Group struct {
	Name        string
	BaseURL     string
	Workspace   string
	DisablePush bool
	Projects    []string
}

// yamlGroup mirrors one entry under "groups:" or the top-level
// fields of the YAML config file (single-group, backward compatible).
type yamlGroup struct {
	Name        string   `yaml:"name"`
	BaseURL     string   `yaml:"base_url"`
	Workspace   string   `yaml:"workspace"`
	DisablePush *bool    `yaml:"disable_push"`
	Projects    []string `yaml:"projects"`
}

// yamlConfig mirrors the top-level YAML structure.
type yamlConfig struct {
	yamlGroup `yaml:",inline"`
	Groups    []yamlGroup `yaml:"groups"`
}

const configFilename = "mgit.yaml"

// Find returns the path to the config file.
// Search order: ./mgit.yaml → ~/.config/mgit/config.yaml
func Find() (string, error) {
	if _, err := os.Stat(configFilename); err == nil {
		return configFilename, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}

	global := filepath.Join(home, ".config", "mgit", "config.yaml")
	if _, err := os.Stat(global); err == nil {
		return global, nil
	}

	return "", fmt.Errorf("config file not found: tried %s and ~/.config/mgit/config.yaml", configFilename)
}

// Load reads and parses the YAML config file at path, returning a
// normalized list of groups.
//
// If the file has a top-level "groups" array, each entry becomes a
// group. Otherwise the top-level fields (base_url, workspace,
// disable_push, projects) are treated as a single unnamed group.
//
// For each group, disable_push defaults to true when not specified,
// and workspace is resolved to an absolute path based on the current
// working directory.
func Load(path string) ([]Group, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config: %w", err)
	}

	var raw yamlConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("cannot parse config: %w", err)
	}

	src := raw.Groups
	if len(src) == 0 {
		src = []yamlGroup{raw.yamlGroup}
	}

	groups := make([]Group, len(src))
	for i, g := range src {
		group, err := normalize(g)
		if err != nil {
			return nil, err
		}
		groups[i] = group
	}

	return groups, nil
}

// Filter returns the group whose Name matches name.
func Filter(groups []Group, name string) ([]Group, error) {
	for _, g := range groups {
		if g.Name == name {
			return []Group{g}, nil
		}
	}
	return nil, fmt.Errorf("group not found: %s", name)
}

func normalize(g yamlGroup) (Group, error) {
	workspace := g.Workspace
	if workspace == "" {
		workspace = "."
	}
	if !filepath.IsAbs(workspace) {
		wd, err := os.Getwd()
		if err != nil {
			return Group{}, fmt.Errorf("cannot determine working directory: %w", err)
		}
		workspace = filepath.Join(wd, workspace)
	}

	disablePush := true
	if g.DisablePush != nil {
		disablePush = *g.DisablePush
	}

	return Group{
		Name:        g.Name,
		BaseURL:     g.BaseURL,
		Workspace:   workspace,
		DisablePush: disablePush,
		Projects:    g.Projects,
	}, nil
}
