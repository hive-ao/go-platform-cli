// @author Seok Kyun. Choi.
// @since 2026-07-03
package cliutil

import (
	"fmt"
	"time"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cache"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// CachePath resolves the cache file path: cache.path config value (used as
// is, without profile separation), falling back to the profile's default
// path (cache.json for the "default" profile, cache-<profile>.json
// otherwise). Unlike the registry, there is no dedicated
// --cache flag — the cache is TTL-bound, so there is little need to point
// it elsewhere per invocation.
func CachePath(cfg *config.Config) (string, error) {
	if cfg.Cache.Path != "" {
		return cfg.Cache.Path, nil
	}
	def, err := cache.DefaultPath()
	if err != nil {
		return "", err
	}
	return profilePath(def, cfg.Active)
}

func cacheTTL(cfg *config.Config) time.Duration {
	minutes := cfg.Cache.TTLMinutes
	if minutes <= 0 {
		minutes = 1440
	}
	return time.Duration(minutes) * time.Minute
}

// ResolveProject resolves a project code to its Dooray identifiers
// ({ID, WikiID, DriveID}), preferring a fresh cache.json entry and falling
// back to the Dooray API (dooray.Client.FindProject) on a cache miss or
// --refresh. A fresh API lookup is written back to the cache.
func ResolveProject(flags *pflag.FlagSet, cfg *config.Config, client *dooray.Client, code string) (*dooray.ProjectInfo, error) {
	cachePath, err := CachePath(cfg)
	if err != nil {
		return client.FindProject(code)
	}

	refresh, _ := flags.GetBool("refresh")
	c := cache.Load(cachePath)

	if !refresh {
		if entry := c.Project(code, cacheTTL(cfg)); entry != nil {
			return &dooray.ProjectInfo{ID: entry.ID, WikiID: entry.WikiID, DriveID: entry.DriveID, Code: code}, nil
		}
	}

	info, err := client.FindProject(code)
	if err != nil {
		return nil, err
	}

	c.SetProject(code, info.ID, info.WikiID, info.DriveID, "")
	_ = c.Save(cachePath)

	return info, nil
}

// ResolveWikiHomePage resolves the home page ID of the wiki for the given
// project code, sharing the same cache entry as ResolveProject. Dooray
// requires parentPageId even for root-level wiki pages, and computing it
// (dooray.Client.FetchWikiHomePageID) is a second, separate full paginated
// scan of GET /wiki/v1/wikis — caching it avoids repeating that scan on
// every `wiki create` invocation that omits --parent.
func ResolveWikiHomePage(flags *pflag.FlagSet, cfg *config.Config, client *dooray.Client, code, wikiID string) (string, error) {
	cachePath, err := CachePath(cfg)
	if err != nil {
		return client.FetchWikiHomePageID(wikiID)
	}

	refresh, _ := flags.GetBool("refresh")
	c := cache.Load(cachePath)

	if !refresh {
		if entry := c.Project(code, cacheTTL(cfg)); entry != nil && entry.WikiHomePageID != "" {
			return entry.WikiHomePageID, nil
		}
	}

	pageID, err := client.FetchWikiHomePageID(wikiID)
	if err != nil {
		return "", err
	}

	c.SetProject(code, "", "", "", pageID)
	_ = c.Save(cachePath)

	return pageID, nil
}

// ResolveDriveID resolves the drive to operate on for commands that create a
// new file/folder (`drive file upload`, `drive folder create`, `drive file
// list`) — operations with no existing file ID to derive a drive from the
// way file/{file-id}-scoped commands do via GetFileMeta. An explicit
// --drive-id flag takes priority; otherwise --project (or
// DOORAY_CLI_PROJECT) is resolved to the project's own drive, the same path
// ResolveProject already uses for WikiID.
func ResolveDriveID(flags *pflag.FlagSet, cfg *config.Config, client *dooray.Client) (string, error) {
	if flags != nil {
		if id, _ := flags.GetString("drive-id"); id != "" {
			return id, nil
		}
	}
	project, err := ProjectCode(flags)
	if err != nil {
		return "", fmt.Errorf("드라이브를 지정해야 합니다 (--drive-id 플래그 또는 --project 플래그/DOORAY_CLI_PROJECT 환경변수)")
	}
	info, err := ResolveProject(flags, cfg, client, project)
	if err != nil {
		return "", err
	}
	if info.DriveID == "" {
		return "", fmt.Errorf("프로젝트 %q에 드라이브가 없습니다", project)
	}
	return info.DriveID, nil
}
