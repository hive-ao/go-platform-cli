// @author Seok Kyun. Choi.
// @since 2026-10-10
package config

import (
	"fmt"
	"sort"
	"strings"
)

// DefaultProfile is the profile name used when --profile is not given.
const DefaultProfile = "default"

// Profile is one SonarQube connection. Server (self-hosted) and Cloud use the
// same fields; Organization is required only for Cloud.
type Profile struct {
	// URL is the instance base URL (http://localhost:9000, https://sonarcloud.io).
	URL string `yaml:"url"`
	// Token is a user token (My Account › Security). Never logged.
	Token string `yaml:"token"`
	// Type is "server" or "cloud". Empty detects it from the URL host.
	Type string `yaml:"type"`
	// Organization is the Cloud organization key. Ignored for Server.
	Organization string `yaml:"organization"`
	// Timeout is the request timeout in seconds (default 30).
	Timeout int `yaml:"timeout"`
}

// Output controls how command results are rendered.
type Output struct {
	Format string `yaml:"format"`
	Color  bool   `yaml:"color"`
	Pager  bool   `yaml:"pager"`
}

// Agent controls whether AI 에이전트 모드 is active. When Enabled, every
// command always emits JSON (see cliutil.WriteResult/PrintAgentError).
type Agent struct {
	Enabled bool `yaml:"enabled"`
}

// File is the on-disk layout of ~/.sonar-cli/config.yaml.
type File struct {
	Default  Profile            `yaml:"default"`
	Profiles map[string]Profile `yaml:"profiles,omitempty"`
	Output   Output             `yaml:"output"`
	Agent    Agent              `yaml:"agent"`
}

// Config is the resolved configuration: the selected profile with
// environment variables and flags applied.
type Config struct {
	// ProfileName is the selected profile.
	ProfileName string
	Profile     Profile
	Output      Output
	Agent       Agent
}

func defaultOutput() Output { return Output{Format: "human", Color: true, Pager: true} }

// profile returns the named profile. "" and "default" select File.Default.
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
