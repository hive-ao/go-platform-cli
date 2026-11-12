// Package apicmd is the raw escape hatch to the Cloudflare API. GET and HEAD
// go through; POST·PUT·PATCH need "api <METHOD>" in the allow file; DELETE is
// never sent (pkg/rawapi).
package apicmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// policy blocks the GETs that return a tunnel token, which is the credential
// itself. Prefix makes a path written with "client/v4" match the same rules.
var policy = rawapi.Policy{
	Bin:    "cloudflare-cli",
	Prefix: "client/v4",
	Blocked: []rawapi.Rule{
		{Pattern: "accounts/*/cfd_tunnel/*/token", Reason: "터널 토큰이 온다"},
		{Pattern: "accounts/*/warp_connector/*/token", Reason: "커넥터 토큰이 온다"},
	},
}

// NewCommand returns the `api` command.
func NewCommand() *cobra.Command {
	var f *rawapi.Flags
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "Cloudflare API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `Cloudflare API 경로를 부르고 응답을 그대로 돌려준다(JSON이면 JSON, --agent면 data에).
경로는 호스트 뒤 부분이다(예: zones, zones/<id>/settings — client/v4 뒤 부분).
-f key=value는 쿼리 문자열이다. -X로 메서드를 고른다(기본 GET).
POST·PUT·PATCH는 ~/.config/hive-cli/allow.yaml의 cloudflare-cli에 "api POST"처럼
사람이 적어 둔 메서드만 보내고, 본문은 --input <파일|->로 준다. DELETE는 allow.yaml로도 열리지 않는다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := f.Parse(args[0], cmd.InOrStdin())
			if err != nil {
				return err
			}
			if strings.Contains(strings.ToLower(req.Path), "%2f") {
				return fmt.Errorf("Cloudflare 경로에는 인코딩된 슬래시(%%2F)를 쓸 수 없습니다")
			}
			if err := policy.Check(req); err != nil {
				return err
			}
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()
			resp, err := client.Raw(ctx, req.Method, "/"+req.Path, req.Query, req.Body)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, rawapi.Data(resp.Body), nil)
		},
	}

	f = rawapi.Bind(cmd.Flags())
	return cmd
}
