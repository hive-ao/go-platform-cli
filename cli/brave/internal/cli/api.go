// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// policy에는 값 노출 경로가 없다 — Brave Search API의 GET은 비밀 값을 돌려주지 않는다.
var policy = rawapi.Policy{Bin: bin}

func newAPICmd() *cobra.Command {
	var f *rawapi.Flags
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "Brave Search API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `Brave Search API(https://api.search.brave.com/res/v1) 경로를 부르고 응답을 그대로 돌려준다.
경로는 /res/v1 뒤 부분이다(예: web/search, news/search). -f key=value는 쿼리 문자열이다.
POST·PUT·PATCH는 ~/.config/hive-cli/allow.yaml의 brave-cli에 "api POST"처럼 사람이 적어 둔
메서드만 보내고, 본문은 --input <파일|->로 준다. DELETE는 allow.yaml로도 열리지 않는다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := f.Parse(args[0], cmd.InOrStdin())
			if err != nil {
				return err
			}
			if err := policy.Check(req); err != nil {
				return err
			}
			cfg, c, err := connect(cmd)
			if err != nil {
				return err
			}
			resp, err := c.Raw(cmd.Context(), req.Method, req.Path, req.Query, req.Body)
			if err != nil {
				return err
			}
			return writeResult(cmd.OutOrStdout(), cfg, rawapi.Data(resp.Body), nil)
		},
	}
	f = rawapi.Bind(cmd.Flags())
	return cmd
}
