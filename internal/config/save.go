// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// SaveProfile writes profiles.<name> of the YAML config file at path,
// preserving other profiles and sections. An empty region keeps the
// profile's existing region. default.profile is set to "default" only when
// absent. Comments in an existing file are not preserved. The file is
// written with mode 0600 (also when it already existed with another mode).
func SaveProfile(path, name string, p Profile) error {
	doc := map[string]any{}
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("기존 설정 파일을 해석할 수 없습니다 (%s): %w", path, err)
		}
		if doc == nil {
			doc = map[string]any{}
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}

	profiles, _ := doc["profiles"].(map[string]any)
	if profiles == nil {
		profiles = map[string]any{}
	}
	prof, _ := profiles[name].(map[string]any)
	if prof == nil {
		prof = map[string]any{}
	}
	prof["access_key_id"] = p.AccessKeyID
	prof["secret_access_key"] = p.SecretAccessKey
	if p.Region != "" {
		prof["region"] = p.Region
	}
	profiles[name] = prof
	doc["profiles"] = profiles

	def, _ := doc["default"].(map[string]any)
	if def == nil {
		def = map[string]any{}
	}
	if v, _ := def["profile"].(string); v == "" {
		def["profile"] = DefaultProfile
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
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("설정 파일 권한을 600으로 바꿀 수 없습니다 (%s): %w", path, err)
	}
	return nil
}
