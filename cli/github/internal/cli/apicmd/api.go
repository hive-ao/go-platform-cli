// Package apicmd is the raw escape hatch to the GitHub REST API. GET and HEAD
// go through; POST·PUT·PATCH need "api <METHOD>" in the allow file; DELETE is
// never sent (pkg/rawapi).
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
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// policy has no value-exposure paths: no GitHub GET is known to return a
// secret value (Actions secrets list names only).
var policy = rawapi.Policy{Bin: cliutil.BinName}

// NewCommand returns the `api` command.
func NewCommand() *cobra.Command {
	var f *rawapi.Flags
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "GitHub REST API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `GitHub REST API 경로를 부르고 응답을 그대로 돌려준다(JSON이면 JSON, --agent면 data에).
경로는 /를 빼고 써도 된다(예: repos/OWNER/REPO/commits). {owner}·{repo}는 --repo(또는 GITHUB_CLI_REPO)로 채운다.
-f key=value는 쿼리 문자열이다. --paginate는 GET의 배열 응답을 모든 페이지에서 모아 하나로 돌려준다.
-X로 메서드를 고른다(기본 GET). POST·PUT·PATCH는 ~/.config/hive-cli/allow.yaml의 github-cli에 "api POST"처럼
사람이 적어 둔 메서드만 보내고, 본문은 --input <파일|->로 준다. DELETE는 allow.yaml로도 열리지 않는다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := expand(cmd, args[0])
			if err != nil {
				return err
			}
			req, err := f.Parse(path, cmd.InOrStdin())
			if err != nil {
				return err
			}
			if err := policy.Check(req); err != nil {
				return err
			}
			paginate, _ := cmd.Flags().GetBool("paginate")
			if paginate && req.Method != "GET" {
				return fmt.Errorf("--paginate는 GET에서만 쓸 수 있습니다")
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}
			target := req.Path
			if len(req.Query) > 0 {
				target += "?" + req.Query.Encode()
			}
			var body any
			if req.Body != nil {
				body = json.RawMessage(req.Body)
			}
			var all []json.RawMessage
			for {
				hr, err := client.NewRequest(req.Method, target, body)
				if err != nil {
					return err
				}
				var raw json.RawMessage
				resp, err := client.Do(cmd.Context(), hr, &raw)
				if err != nil {
					return err
				}
				if !paginate {
					return cliutil.WriteResult(cmd.OutOrStdout(), cfg, rawapi.Data(raw), nil)
				}
				var page []json.RawMessage
				if err := json.Unmarshal(raw, &page); err != nil {
					return fmt.Errorf("--paginate는 배열 응답에만 쓴다: %w", err)
				}
				all = append(all, page...)
				if resp.NextPage == 0 {
					break
				}
				target = setPage(target, resp.NextPage)
			}
			if all == nil {
				all = []json.RawMessage{}
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, all, &cliutil.Meta{Total: len(all)})
		},
	}
	f = rawapi.Bind(cmd.Flags())
	cmd.Flags().Bool("paginate", false, "GET의 배열 응답을 모든 페이지에서 모은다")
	return cmd
}

// expand fills {owner} and {repo} in the path argument.
func expand(cmd *cobra.Command, p string) (string, error) {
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
