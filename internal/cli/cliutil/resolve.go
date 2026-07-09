// @author Seok Kyun. Choi.
// @since 2026-07-03
package cliutil

import (
	"time"

	"github.com/spf13/pflag"

	"github.com/syaku/go-dooray-cli/internal/cache"
	"github.com/syaku/go-dooray-cli/internal/config"
	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray"
)

// CachePath resolves the cache file path: cache.path config value, falling
// back to cache.DefaultPath(). Unlike the registry, there is no dedicated
// --cache flag — the cache is TTL-bound, so there is little need to point
// it elsewhere per invocation.
func CachePath(cfg *config.Config) (string, error) {
	return cache.ResolvePath("", cfg.Cache.Path)
}

func cacheTTL(cfg *config.Config) time.Duration {
	minutes := cfg.Cache.TTLMinutes
	if minutes <= 0 {
		minutes = 1440
	}
	return time.Duration(minutes) * time.Minute
}

// ResolveProject resolves a project code to its Dooray identifiers
// ({ID, WikiID}), preferring a fresh cache.json entry and falling back to
// the Dooray API (dooray.Client.FindProject) on a cache miss or --refresh.
// A fresh API lookup is written back to the cache.
func ResolveProject(flags *pflag.FlagSet, cfg *config.Config, client *dooray.Client, code string) (*dooray.ProjectInfo, error) {
	cachePath, err := CachePath(cfg)
	if err != nil {
		return client.FindProject(code)
	}

	refresh, _ := flags.GetBool("refresh")
	c := cache.Load(cachePath)

	if !refresh {
		if entry := c.Project(code, cacheTTL(cfg)); entry != nil {
			return &dooray.ProjectInfo{ID: entry.ID, WikiID: entry.WikiID, Code: code}, nil
		}
	}

	info, err := client.FindProject(code)
	if err != nil {
		return nil, err
	}

	c.SetProject(code, info.ID, info.WikiID, "")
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

	c.SetProject(code, "", "", pageID)
	_ = c.Save(cachePath)

	return pageID, nil
}
