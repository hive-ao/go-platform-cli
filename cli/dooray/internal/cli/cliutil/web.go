// @author Seok Kyun. Choi.
// @since 2026-12-28

package cliutil

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cache"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

const webProbeTimeout = 3 * time.Second

// webProbeTransport is replaced in tests.
var webProbeTransport = http.DefaultTransport

// publicMailDomains are mail services anyone can sign up to, so their name
// says nothing about the company's Dooray address.
var publicMailDomains = map[string]bool{
	"gmail.com": true, "naver.com": true, "daum.net": true, "hanmail.net": true, "kakao.com": true,
	"outlook.com": true, "hotmail.com": true, "icloud.com": true, "nate.com": true,
}

var webNameRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// meGetter is the part of dooray.Client the address guess needs.
type meGetter interface {
	GetMe() (*dooray.Me, error)
}

// WebBase returns the company's web address without a trailing "/", or ""
// when it cannot be found. It tries, in order: the profile's web, another
// profile of the same tenant, the cache, and a guess from the account's mail
// domain that the sign-in page confirms. It never fails the command and
// never writes the config file.
func WebBase(flags *pflag.FlagSet, cfg *config.Config, client meGetter) string {
	if cfg.Dooray.Web != "" {
		return strings.TrimRight(cfg.Dooray.Web, "/")
	}
	tenant := config.TenantOf(cfg.Dooray.Token)
	if web := cfg.SameTenantWeb(tenant); web != "" {
		return strings.TrimRight(web, "/")
	}
	domain := webDomain(cfg.Dooray.Host)

	cachePath, err := CachePath(cfg)
	if err != nil || tenant == "" {
		cachePath = ""
	}
	if refresh, _ := flags.GetBool("refresh"); !refresh && cachePath != "" {
		if entry := cache.Load(cachePath).Web(tenant, cacheTTL(cfg)); entry != nil {
			return entry.URL
		}
	}
	if domain == "" {
		return ""
	}

	web, known := guessWeb(client, domain)
	if known && cachePath != "" {
		c := cache.Load(cachePath)
		c.SetWeb(tenant, web)
		_ = c.Save(cachePath)
	}
	return web
}

// TaskURL returns the web address of one post, or "" without a base or id.
func TaskURL(base, postID string) string {
	if base == "" || postID == "" {
		return ""
	}
	return base + "/task/" + postID
}

// WikiURL returns the web address of one wiki page, or "" without a base.
func WikiURL(base, wikiID, pageID string) string {
	if base == "" || wikiID == "" || pageID == "" {
		return ""
	}
	return base + "/wiki/" + wikiID + "/" + pageID
}

// webDomain returns <domain> for an API host of the form api.<domain>.
func webDomain(apiHost string) string {
	u, err := url.Parse(apiHost)
	if err != nil {
		return ""
	}
	domain, ok := strings.CutPrefix(strings.ToLower(u.Hostname()), "api.")
	if !ok || !strings.Contains(domain, ".") {
		return ""
	}
	return domain
}

// guessWeb builds an address from the mail domain and keeps it only when its
// sign-in page redirects (a company that does not exist answers 404). known
// is false when the answer may differ next time (API or network failure).
func guessWeb(client meGetter, domain string) (web string, known bool) {
	me, err := client.GetMe()
	if err != nil || me == nil {
		return "", false
	}
	_, mail, ok := strings.Cut(strings.ToLower(strings.TrimSpace(me.ExternalEmailAddress)), "@")
	if !ok || publicMailDomains[mail] {
		return "", true
	}
	name, _, _ := strings.Cut(mail, ".")
	if !webNameRe.MatchString(name) {
		return "", true
	}

	web = "https://" + name + "." + domain
	probe := &http.Client{
		Transport: webProbeTransport,
		Timeout:   webProbeTimeout,
		// The redirect itself is the answer.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	// No Authorization header: the guessed host may belong to someone else.
	resp, err := probe.Get(web + "/auth/signin?nextUrl=%2F")
	if err != nil {
		return "", false
	}
	_ = resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusFound:
		return web, true
	case http.StatusNotFound:
		return "", true
	default:
		return "", false
	}
}
