// @author Seok Kyun. Choi.
// @since 2026-10-10
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// SaveProfile writes p as the named profile into the YAML config file at
// path, preserving other profiles and sections already present. "" and
// "default" write the top-level default section. Empty values are not
// written over existing ones except the ones given; timeout is set to 30
// only if absent. Comments in an existing file are not preserved. The file
// is created with mode 0600 because it holds the token.
func SaveProfile(path, name string, p Profile) error {
	f, err := readFile(path)
	if err != nil {
		return err
	}

	cur, _ := f.profile(name)
	if p.URL != "" {
		cur.URL = p.URL
	}
	if p.Token != "" {
		cur.Token = p.Token
	}
	if p.Type != "" {
		cur.Type = p.Type
	}
	if p.Organization != "" {
		cur.Organization = p.Organization
	}
	if cur.Timeout <= 0 {
		cur.Timeout = 30
	}

	if name == "" || name == DefaultProfile {
		f.Default = cur
	} else {
		if f.Profiles == nil {
			f.Profiles = map[string]Profile{}
		}
		f.Profiles[name] = cur
	}

	data, err := yaml.Marshal(f)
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
