// @author Seok Kyun. Choi.
// @since 2026-11-19
// Package credential implements the git credential helper protocol
// (`gitlab-cli credential <get|store|erase>`).
package credential

import (
	"bufio"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// defaultUsername is the username GitLab accepts with a personal access token
// over HTTPS when git did not supply one.
const defaultUsername = "oauth2"

// NewCommand returns the `credential` command.
//
// 등록: git config --global credential.https://<호스트>.helper '!gitlab-cli credential'
//
// get은 프로필 host가 요청 host와 같은 것의 토큰을 username/password로 낸다.
// store·erase는 아무것도 하지 않는다. 출력은 git 규약 그대로라 --agent 봉투·페이저를 타지 않는다.
func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "credential <get|store|erase>",
		Short: "git credential helper (get은 프로필 토큰을 내고 store·erase는 아무것도 하지 않는다)",
		Long: `git credential helper다. 등록 예:

  git config --global credential.https://gitlab.example.com.helper '!gitlab-cli credential'

get은 요청 host와 같은 host의 프로필 토큰을 username/password로 낸다.
맞는 프로필이 없거나 토큰이 비어 있으면 아무것도 내지 않고 종료 코드 0이다.
store·erase는 stdin을 버리고 아무것도 하지 않는다(디스크에 쓰지 않는다).`,
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			attrs := readAttrs(cmd.InOrStdin())
			if len(args) == 1 && args[0] == "get" {
				token, ok := lookup(cmd, attrs)
				if ok {
					user := attrs["username"]
					if user == "" {
						user = defaultUsername
					}
					fmt.Fprintf(cmd.OutOrStdout(), "username=%s\npassword=%s\n", user, token)
				}
			}
			return nil
		},
	}
}

// readAttrs parses git's key=value lines until a blank line or EOF.
func readAttrs(r io.Reader) map[string]string {
	attrs := map[string]string{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if line == "" {
			break
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			attrs[k] = v
		}
	}
	return attrs
}

// lookup returns the token of the profile whose host matches the request.
// The active profile (with flag/env overrides) wins, else the first by name.
func lookup(cmd *cobra.Command, attrs map[string]string) (string, bool) {
	if attrs["protocol"] != "https" || attrs["host"] == "" {
		return "", false
	}
	want := normalizeHost(attrs["host"])

	if cfg, err := config.Load(cmd.Flags()); err == nil {
		if cfg.Default.Token != "" && hostOf(cfg.Default.Host) == want {
			return cfg.Default.Token, true
		}
	}

	names, byName, _, err := config.Profiles(cmd.Flags())
	if err != nil {
		return "", false
	}
	for _, n := range names {
		p := byName[n]
		if p.Token != "" && hostOf(p.Host) == want {
			return p.Token, true
		}
	}
	return "", false
}

// hostOf extracts the host[:port] of a profile host (URL or bare host).
func hostOf(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return normalizeHost(u.Host)
}

// normalizeHost lowercases and drops the default https port.
func normalizeHost(h string) string {
	return strings.TrimSuffix(strings.ToLower(h), ":443")
}
