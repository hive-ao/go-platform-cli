// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// SaveProfile은 p의 비지 않은 값을 이름 붙은 프로필에 합쳐 설정 파일(path)에 쓴다.
// ""과 "default"는 최상위 default 절이다. 다른 프로필·절은 보존하고 주석은 보존하지 않는다.
// 토큰이 들어 있어 권한 600으로 만든다.
func SaveProfile(path, name string, p Profile) error {
	return update(path, name, func(cur *Profile) {
		if p.URL != "" {
			cur.URL = p.URL
		}
		if p.Token != "" {
			cur.Token = p.Token
		}
		if p.Version != "" {
			cur.Version = p.Version
		}
	})
}

// ClearToken은 이름 붙은 프로필의 토큰만 지운다. 파일이 없으면 지울 것이 없어 false다.
func ClearToken(path, name string) (cleared bool, err error) {
	if _, statErr := os.Stat(path); statErr != nil {
		if os.IsNotExist(statErr) {
			return false, nil
		}
		return false, statErr
	}
	err = update(path, name, func(cur *Profile) {
		cleared = cur.Token != ""
		cur.Token = ""
	})
	return cleared, err
}

func update(path, name string, mutate func(*Profile)) error {
	f, err := readFile(path)
	if err != nil {
		return err
	}
	cur, err := f.profile(name)
	if err != nil {
		// 새 프로필 이름이면 비어 있는 프로필에서 시작한다.
		cur = Profile{}
	}
	mutate(&cur)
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
