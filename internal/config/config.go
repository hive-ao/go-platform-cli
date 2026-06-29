// @author Seok Kyun. Choi.
// @since 2026-06-24
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config is the top-level configuration for go-dooray-cli.
type Config struct {
	Dooray DoorayConfig `yaml:"dooray"`
}

// DoorayConfig holds Dooray API connection settings.
type DoorayConfig struct {
	Host     string `yaml:"host"`
	Token    string `yaml:"token"`
	Web      string `yaml:"web"`
	Registry string `yaml:"registry"`
}

// Load reads config.yaml from the given path.
// If path is empty, searches ./config.yaml then ~/.config/dooray-cli/config.yaml.
func Load(path string) (*Config, error) {
	if path == "" {
		path = findConfigPath()
	}
	if path == "" {
		return nil, fmt.Errorf("config file not found: create config.yaml or use -c flag")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Dooray.Host == "" {
		return nil, fmt.Errorf("dooray.host is required")
	}
	if cfg.Dooray.Token == "" {
		return nil, fmt.Errorf("dooray.token is required")
	}
	return &cfg, nil
}

func findConfigPath() string {
	if _, err := os.Stat("config.yaml"); err == nil {
		return "config.yaml"
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	p := filepath.Join(home, ".config", "dooray-cli", "config.yaml")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}
