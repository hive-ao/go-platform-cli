// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// Save는 설정 파일 path의 프로필 profile에 values(bot_token·api_id·api_hash·session)를 쓴다.
// 다른 최상위 섹션·키는 그대로 둔다(주석은 보존되지 않는다). "default" 프로필에 profiles.default가
// 없으면 default.*에, 그 밖에는 profiles.<이름>.*에 쓴다. 파일은 0600이다.
// TELEGRAM_CLI_CONFIG_DATA가 있으면 파일에 쓰지 않고 configsrc.ErrReadOnly로 거절한다.
func Save(path, profile string, values map[string]any) error {
	if err := configsrc.CheckWritable(ConfigDataEnv); err != nil {
		return err
	}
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
	target := def
	if entry, ok := profiles[profile].(map[string]any); ok {
		target = entry
	} else if profile != DefaultProfile {
		if profiles == nil {
			profiles = map[string]any{}
		}
		target = map[string]any{}
		profiles[profile] = target
		doc["profiles"] = profiles
	}
	for k, v := range values {
		target[k] = v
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
