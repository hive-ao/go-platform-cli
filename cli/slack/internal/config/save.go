// @author Seok Kyun. Choi.
// @since 2026-08-23
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// SaveDefault writes botToken for profile into the YAML config file at
// path, preserving any other top-level sections (output, agent, other
// profiles) and keys already present. For the profile "default" without a
// profiles.default entry it writes default.bot_token (as before profiles
// existed); otherwise it writes profiles.<profile>.bot_token. default.timeout
// is set to 30 only if not already present. Comments in an existing file
// are not preserved (yaml.v3 does not round-trip them through a plain map).
func SaveDefault(path, profile, botToken string) error {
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
	if _, ok := def["timeout"]; !ok {
		def["timeout"] = 30
	}
	doc["default"] = def

	profiles, _ := doc["profiles"].(map[string]any)
	if entry, ok := profiles[profile].(map[string]any); ok {
		entry["bot_token"] = botToken
	} else if profile == DefaultProfile {
		def["bot_token"] = botToken
	} else {
		if profiles == nil {
			profiles = map[string]any{}
		}
		profiles[profile] = map[string]any{"bot_token": botToken}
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
