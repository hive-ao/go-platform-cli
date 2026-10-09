// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// SaveDefault writes credentials_file/default_property into the "default"
// section of the YAML config file at path, preserving other top-level
// sections and keys already present. Empty values are not written;
// default.timeout is set to 30 only if absent. Comments in an existing file
// are not preserved.
func SaveDefault(path, credentialsFile, property string) error {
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
	if credentialsFile != "" {
		def["credentials_file"] = credentialsFile
	}
	if property != "" {
		def["default_property"] = property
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
