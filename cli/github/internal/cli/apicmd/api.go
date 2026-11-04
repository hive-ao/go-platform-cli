// Package apicmd is a read-only escape hatch to the GitHub REST API: GET only.
package apicmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// NewCommand returns the `api` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "GitHub REST API를 GET으로만 부른다 (읽기 전용 — 쓰기·삭제 메서드 없음)",
		Long: `GitHub REST API 경로를 GET으로 부르고 응답 JSON을 그대로 돌려준다(--agent면 data에).
경로는 /를 빼고 써도 된다(예: repos/OWNER/REPO/commits). {owner}·{repo}는 --repo(또는 GITHUB_CLI_REPO)로 채운다.
-f key=value는 쿼리 문자열이다. --paginate는 배열 응답을 모든 페이지에서 모아 하나로 돌려준다.
POST·PUT·PATCH·DELETE는 없다 — 쓰기는 각 전용 커맨드를 쓴다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			path, err := expand(cmd, args[0])
			if err != nil {
				return err
			}
			fields, _ := cmd.Flags().GetStringArray("field")
			q := url.Values{}
			for _, f := range fields {
				k, v, ok := strings.Cut(f, "=")
				if !ok || k == "" {
					return fmt.Errorf("-f는 key=value여야 합니다: %q", f)
				}
				q.Add(k, v)
			}
			if len(q) > 0 {
				sep := "?"
				if strings.Contains(path, "?") {
					sep = "&"
				}
				path += sep + q.Encode()
			}
			paginate, _ := cmd.Flags().GetBool("paginate")
			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}
			var all []json.RawMessage
			for {
				req, err := client.NewRequest("GET", path, nil)
				if err != nil {
					return err
				}
				var body json.RawMessage
				resp, err := client.Do(cmd.Context(), req, &body)
				if err != nil {
					return err
				}
				if !paginate {
					return cliutil.WriteResult(cmd.OutOrStdout(), cfg, body, nil)
				}
				var page []json.RawMessage
				if err := json.Unmarshal(body, &page); err != nil {
					return fmt.Errorf("--paginate는 배열 응답에만 쓴다: %w", err)
				}
				all = append(all, page...)
				if resp.NextPage == 0 {
					break
				}
				path = setPage(path, resp.NextPage)
			}
			if all == nil {
				all = []json.RawMessage{}
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, all, &cliutil.Meta{Total: len(all)})
		},
	}
	cmd.Flags().StringArrayP("field", "f", nil, "쿼리 문자열 key=value(여러 번)")
	cmd.Flags().Bool("paginate", false, "배열 응답을 모든 페이지에서 모은다")
	return cmd
}

func expand(cmd *cobra.Command, p string) (string, error) {
	p = strings.TrimPrefix(strings.TrimSpace(p), "/")
	if p == "" {
		return "", fmt.Errorf("경로가 비었습니다")
	}
	if strings.Contains(p, "://") {
		return "", fmt.Errorf("전체 URL이 아니라 API 경로를 주세요(예: repos/OWNER/REPO)")
	}
	if strings.Contains(p, "{owner}") || strings.Contains(p, "{repo}") {
		owner, name, err := cliutil.RepoRef(cmd.Flags())
		if err != nil {
			return "", err
		}
		p = strings.ReplaceAll(strings.ReplaceAll(p, "{owner}", owner), "{repo}", name)
	}
	return p, nil
}

func setPage(path string, page int) string {
	base, rawq, _ := strings.Cut(path, "?")
	q, _ := url.ParseQuery(rawq)
	q.Set("page", fmt.Sprint(page))
	return base + "?" + q.Encode()
}
