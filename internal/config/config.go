// @author Seok Kyun. Choi.
// @since 2026-06-07
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds the gg configuration loaded from a YAML file.
type Config struct {
	BaseURL     string   `yaml:"base_url"`
	Workspace   string   `yaml:"workspace"`
	DisablePush bool     `yaml:"disable_push"`
	Projects    []string `yaml:"projects"`
}

const configFilename = "mgit.yaml"

// Find returns the path to the config file.
// Search order: ./gg.yaml → ~/.config/gg/config.yaml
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

// Load reads and parses the YAML config file at path.
// disable_push defaults to true when not specified.
// workspace is resolved to an absolute path based on the current working directory.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config: %w", err)
	}

	cfg := Config{
		DisablePush: true,
		Workspace:   ".",
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("cannot parse config: %w", err)
	}

	if !filepath.IsAbs(cfg.Workspace) {
		wd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("cannot determine working directory: %w", err)
		}
		cfg.Workspace = filepath.Join(wd, cfg.Workspace)
	}

	return &cfg, nil
}
