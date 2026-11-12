// Package apicmd is the raw escape hatch to the Grafana HTTP API. GET and HEAD
// go through; POST·PUT·PATCH need "api <METHOD>" in the allow file; DELETE is
// never sent (pkg/rawapi).
package apicmd

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"

	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// policy has no value-exposure paths: no Grafana GET is known to return a
// secret value (service account tokens are shown only on creation).
var policy = rawapi.Policy{Bin: "grafana-cli"}

// NewCommand returns the `api` command.
func NewCommand() *cobra.Command {
	var f *rawapi.Flags
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "Grafana HTTP API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `Grafana API 경로를 부르고 응답을 그대로 돌려준다(JSON이면 JSON, --agent면 data에).
경로는 호스트 뒤 부분이다(예: api/search, /api/dashboards/uid/<uid>).
-f key=value는 쿼리 문자열이다. -X로 메서드를 고른다(기본 GET).
POST·PUT·PATCH는 ~/.config/hive-cli/allow.yaml의 grafana-cli에 "api POST"처럼
사람이 적어 둔 메서드만 보내고, 본문은 --input <파일|->로 준다. DELETE는 allow.yaml로도 열리지 않는다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := f.Parse(args[0], cmd.InOrStdin())
			if err != nil {
				return err
			}
			if err := policy.Check(req); err != nil {
				return err
			}
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}
			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			resp, err := client.Raw(cmd.Context(), req.Method, "/"+req.Path, req.Query, req.Body)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, rawapi.Data(resp.Body), nil)
		},
	}
	f = rawapi.Bind(cmd.Flags())
	return cmd
}
