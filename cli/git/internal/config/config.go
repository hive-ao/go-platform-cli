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
// base_url, workspace, and disable_push. Used by the clone command.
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
	yamlGroup         `yaml:",inline"`
	Groups            []yamlGroup `yaml:"groups"`
	ProtectedBranches []string    `yaml:"protected_branches"`
}

// DefaultProtectedBranches are always protected, with or without a config
// file. The config file's protected_branches list adds to this set, it
// does not replace it.
var DefaultProtectedBranches = []string{"main", "master", "develop"}

// DefaultPath returns the default config file path, ~/.git-cli/config.yaml.
// Used by the clone command when --config is not given.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".git-cli", "config.yaml"), nil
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
		return nil, fmt.Errorf("설정 파일을 읽을 수 없습니다: %w", err)
	}

	var raw yamlConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("설정 파일을 해석할 수 없습니다: %w", err)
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

// LoadProtectedBranches reads the top-level protected_branches list from
// the YAML config file at path and merges it with
// DefaultProtectedBranches. A missing config file is not an error — only
// the defaults apply, since pass-through commands don't require a config
// file to exist.
func LoadProtectedBranches(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return DefaultProtectedBranches, nil
	}
	if err != nil {
		return nil, fmt.Errorf("설정 파일을 읽을 수 없습니다: %w", err)
	}

	var raw yamlConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("설정 파일을 해석할 수 없습니다: %w", err)
	}

	branches := append([]string{}, DefaultProtectedBranches...)
	branches = append(branches, raw.ProtectedBranches...)
	return branches, nil
}

// Filter returns the group whose Name matches name.
func Filter(groups []Group, name string) ([]Group, error) {
	for _, g := range groups {
		if g.Name == name {
			return []Group{g}, nil
		}
	}
	return nil, fmt.Errorf("그룹을 찾을 수 없습니다: %s", name)
}

func normalize(g yamlGroup) (Group, error) {
	workspace := g.Workspace
	if workspace == "" {
		workspace = "."
	}
	if !filepath.IsAbs(workspace) {
		wd, err := os.Getwd()
		if err != nil {
			return Group{}, fmt.Errorf("현재 작업 디렉터리를 확인할 수 없습니다: %w", err)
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
