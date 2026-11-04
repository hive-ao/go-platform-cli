// @author Seok Kyun. Choi.
// @since 2026-10-14
package cliutil

import (
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

func TestCacheAndRegistryPathPerProfile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	flags := pflag.NewFlagSet("t", pflag.ContinueOnError)
	flags.String("registry", "", "")

	def := &config.Config{Active: "default"}
	work := &config.Config{Active: "work"}
	explicit := &config.Config{Active: "work", Cache: config.CacheConfig{Path: "/x/c.json"}, Dooray: config.DoorayConfig{Registry: "/x/r.json"}}

	cases := []struct {
		name string
		got  func() (string, error)
		want string
	}{
		{"default cache", func() (string, error) { return CachePath(def) }, "cache.json"},
		{"work cache", func() (string, error) { return CachePath(work) }, "cache-work.json"},
		{"default registry", func() (string, error) { return RegistryPath(flags, def) }, "registry.json"},
		{"work registry", func() (string, error) { return RegistryPath(flags, work) }, "registry-work.json"},
		{"explicit cache", func() (string, error) { return CachePath(explicit) }, "/x/c.json"},
		{"explicit registry", func() (string, error) { return RegistryPath(flags, explicit) }, "/x/r.json"},
	}
	for _, c := range cases {
		got, err := c.got()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if filepath.Base(got) != filepath.Base(c.want) {
			t.Errorf("%s = %s, want …/%s", c.name, got, c.want)
		}
	}

	if _, err := CachePath(&config.Config{Active: "../evil"}); err == nil {
		t.Error("경로 문자가 든 프로필 이름이 통과됨")
	}
}
