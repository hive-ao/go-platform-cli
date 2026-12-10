// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package apicmd는 Notion API를 직접 부르는 범용 명령이다. GET·HEAD는 그대로 보내고,
// POST·PUT·PATCH는 허용 목록(api <METHOD>)이 있을 때만, DELETE는 보내지 않는다(pkg/rawapi).
package apicmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// Notion GET 중 값이 그대로 노출되는 경로는 알려진 것이 없다(토큰은 응답에 나오지 않는다).
var policy = rawapi.Policy{Bin: "notion-cli", Prefix: "v1"}

// NewCommand는 api 명령이다.
func NewCommand() *cobra.Command {
	var f *rawapi.Flags
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "Notion API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `Notion API 경로를 부르고 응답을 그대로 돌려준다(JSON이면 JSON, --agent면 data에).
경로는 호스트 뒤 부분이다(예: v1/users, /v1/pages/<id>). v1/ 을 생략하면 붙인다.
-f key=value는 쿼리 문자열이다. -X로 메서드를 고른다(기본 GET).
POST·PUT·PATCH는 ~/.config/hive-cli/allow.yaml의 notion-cli에 "api POST"처럼
사람이 적어 둔 메서드만 보내고, 본문은 --input <파일|->로 준다. DELETE는 allow.yaml로도 열리지 않는다.
검색·데이터베이스 조회는 POST지만 typed 명령(search·database query)이 허용 목록 없이 쓸 수 있다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := f.Parse(args[0], cmd.InOrStdin())
			if err != nil {
				return err
			}
			if req.Path != "v1" && !strings.HasPrefix(req.Path, "v1/") {
				req.Path = "v1/" + req.Path
			}
			if err := policy.Check(req); err != nil {
				return err
			}
			cfg, client, err := cliutil.Connect(cmd)
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg, cmd.Context())
			defer cancel()
			resp, err := client.Raw(ctx, req.Method, req.Path, req.Query, req.Body)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, rawapi.Data(resp.Body), nil)
		},
	}
	f = rawapi.Bind(cmd.Flags())
	return cmd
}
