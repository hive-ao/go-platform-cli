// @author Seok Kyun. Choi.
// @since 2026-08-23
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// SaveDefault writes bootstrap_servers/client_id into the "default" section
// of the YAML config file at path, preserving any other top-level sections
// (output, agent) and keys already present — default.timeout is set to 30
// only if not already present. Comments in an existing file are not
// preserved (yaml.v3 does not round-trip them through a plain map).
func SaveDefault(path string, bootstrapServers []string, clientID string) error {
	doc := map[string]any{}

	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("기존 설정 파일을 파싱할 수 없습니다 (%s): %w", path, err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}

	def, _ := doc["default"].(map[string]any)
	if def == nil {
		def = map[string]any{}
	}
	def["bootstrap_servers"] = bootstrapServers
	if clientID != "" {
		def["client_id"] = clientID
	}
	if _, ok := def["timeout"]; !ok {
		def["timeout"] = 30
	}
	doc["default"] = def

	data, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("설정을 직렬화할 수 없습니다: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("설정 디렉터리를 만들 수 없습니다: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("설정 파일을 저장할 수 없습니다 (%s): %w", path, err)
	}
	return nil
}
