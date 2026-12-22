// @author Seok Kyun. Choi.
// @since 2026-11-19
package credential

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// defaultUsername is the username sent when git's request carries none.
// GitHub accepts a personal access or OAuth token as the password for any username.
const defaultUsername = "x-access-token"

// NewCommand returns `credential`, a git credential helper.
//
// Register it with:
//
//	git config --global credential.https://github.com.helper '!github-cli credential'
//
// `get` prints username/password of the profile whose host equals the
// requested host; `store` and `erase` read stdin and do nothing. The command
// never prints through pkg/output, never calls the API and never writes the
// token anywhere but stdout. Anything unresolvable prints nothing and exits 0
// so git falls through to the next helper.
func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "credential <get|store|erase>",
		Short: "git credential helper (프로필 토큰을 git 에 내준다)",
		Long: `git credential helper. 등록 예:
  git config --global credential.https://github.com.helper '!github-cli credential'

get 은 요청 host 와 같은 프로필의 토큰을 username/password 로 출력한다.
store·erase 는 아무것도 하지 않는다(토큰을 디스크에 새로 쓰지 않는다).`,
		Args:          cobra.ExactArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			attrs := parseInput(cmd.InOrStdin())
			if args[0] != "get" {
				return nil
			}
			return get(cmd.OutOrStdout(), attrs, cmd.Flags())
		},
	}
}

// parseInput reads git's key=value lines until a blank line or EOF.
func parseInput(r io.Reader) map[string]string {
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

// get prints the credential for the requested host, or nothing.
func get(out io.Writer, attrs map[string]string, flags *pflag.FlagSet) error {
	if attrs["protocol"] != "https" || attrs["host"] == "" {
		return nil
	}
	want := strings.ToLower(attrs["host"])

	var candidates []*config.Config
	if cfg, err := config.Load(flags); err == nil {
		candidates = append(candidates, cfg)
	}
	if names, _, _, err := config.Profiles(flags); err == nil {
		for _, n := range names {
			if cfg, err := config.LoadProfile(flags, n); err == nil {
				candidates = append(candidates, cfg)
			}
		}
	}

	for _, cfg := range candidates {
		// 요청 host의 프로필만 토큰을 고른다 — 다른 계정의 로그인을 갱신하지 않는다.
		if cfg.TokenSource == config.SourceNone || profileHost(cfg.Default.Host) != want {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		token, err := cfg.AccessToken(ctx)
		cancel()
		if err != nil || token == "" {
			continue
		}
		username := attrs["username"]
		if username == "" {
			username = defaultUsername
		}
		_, err = fmt.Fprintf(out, "username=%s\npassword=%s\n", username, token)
		return err
	}
	return nil
}

// profileHost returns the lower-cased host[:port] a profile targets; an empty
// profile host means github.com.
func profileHost(h string) string {
	h = strings.TrimSpace(h)
	if h == "" {
		return "github.com"
	}
	if !strings.Contains(h, "://") {
		h = "https://" + h
	}
	u, err := url.Parse(h)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Host)
}
