// @author Seok Kyun. Choi.
// @since 2026-07-19
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// SaveProfile writes host/token for the connection profile name into the
// YAML config file at path, preserving any other sections and keys already
// present. The profile "default" without a profiles.default entry is the
// "default" section itself (default.timeout is set to 30 only if absent);
// any other name goes to profiles.<name>. Comments in an existing file are
// not preserved (yaml.v3 does not round-trip them through a plain map).
func SaveProfile(path, name, host, token string) error {
	doc := map[string]any{}

	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("기존 설정 파일을 파싱할 수 없습니다 (%s): %w", path, err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}

	profiles, _ := doc["profiles"].(map[string]any)
	if _, ok := profiles[name]; name == DefaultProfile && !ok {
		def, _ := doc["default"].(map[string]any)
		if def == nil {
			def = map[string]any{}
		}
		def["host"] = host
		def["token"] = token
		if _, ok := def["timeout"]; !ok {
			def["timeout"] = 30
		}
		doc["default"] = def
	} else {
		if profiles == nil {
			profiles = map[string]any{}
		}
		p, _ := profiles[name].(map[string]any)
		if p == nil {
			p = map[string]any{}
		}
		p["host"] = host
		p["token"] = token
		profiles[name] = p
		doc["profiles"] = profiles
	}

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
