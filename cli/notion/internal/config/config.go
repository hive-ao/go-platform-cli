// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"fmt"
	"sort"
	"strings"
)

// DefaultProfile은 --profile이 없을 때 쓰는 프로필 이름이다.
const DefaultProfile = "default"

// Profile은 Notion 연결 하나다.
type Profile struct {
	// URL은 API 주소(기본 https://api.notion.com).
	URL string `yaml:"url,omitempty"`
	// Token은 내부 통합 토큰(Notion › 설정 › 연결 › 통합 개발). 로그에 남기지 않는다.
	Token string `yaml:"token,omitempty"`
	// Version은 Notion-Version 헤더(기본 2022-06-28).
	Version string `yaml:"version,omitempty"`
	// Timeout은 요청 시간 상한(초, 기본 30).
	Timeout int `yaml:"timeout,omitempty"`
}

// Output은 결과 표시 방식이다.
type Output struct {
	Format string `yaml:"format"`
}

// Agent는 AI 에이전트 모드(항상 JSON 봉투)다.
type Agent struct {
	Enabled bool `yaml:"enabled"`
}

// File은 ~/.notion-cli/config.yaml의 모양이다.
type File struct {
	Default  Profile            `yaml:"default"`
	Profiles map[string]Profile `yaml:"profiles,omitempty"`
	Output   Output             `yaml:"output"`
	Agent    Agent              `yaml:"agent"`
}

// Config는 프로필에 환경변수·플래그를 얹은 결과다.
type Config struct {
	ProfileName string
	Profile     Profile
	Output      Output
	Agent       Agent
}

func defaultOutput() Output { return Output{Format: "human"} }

func (f *File) profile(name string) (Profile, error) {
	if name == "" || name == DefaultProfile {
		return f.Default, nil
	}
	if p, ok := f.Profiles[name]; ok {
		return p, nil
	}
	names := []string{DefaultProfile}
	for n := range f.Profiles {
		names = append(names, n)
	}
	sort.Strings(names[1:])
	return Profile{}, fmt.Errorf("프로필 %q이(가) 없습니다 — 사용 가능: %s", name, strings.Join(names, ", "))
}
