// Package apicmd is the raw escape hatch to the YouTube API. GET and HEAD
// go through; POST·PUT·PATCH need "api <METHOD>" in the allow file; DELETE is
// never sent (pkg/rawapi).
package apicmd

import (
	"context"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/youtube"

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// policy has no value-exposure paths: no YouTube GET is known to return a
// secret value.
var policy = rawapi.Policy{Bin: "youtube-cli"}

// NewCommand returns the `api` command.
func NewCommand() *cobra.Command {
	var f *rawapi.Flags
	var which string
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "YouTube REST API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `YouTube API 경로를 부르고 응답을 그대로 돌려준다(JSON이면 JSON, --agent면 data에).
경로는 호스트 뒤 부분이다(예: /youtube/v3/channels -f part=snippet -f mine=true).
--api로 호스트를 고른다: data(youtube, 기본) · analytics(youtubeanalytics, 경로는 /v2/…).
-f key=value는 쿼리 문자열이다. -X로 메서드를 고른다(기본 GET).
POST·PUT·PATCH는 ~/.config/hive-cli/allow.yaml의 youtube-cli에 "api POST"처럼
사람이 적어 둔 메서드만 보내고, 본문은 --input <파일|->로 준다. DELETE는 allow.yaml로도 열리지 않는다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var which2 api.API
			switch which {
			case "data":
				which2 = api.DataAPI
			case "analytics":
				which2 = api.AnalyticsAPI
			default:
				return cliutil.Args("--api는 data 또는 analytics: %q", which)
			}
			req, err := f.Parse(args[0], cmd.InOrStdin())
			if err != nil {
				return err
			}
			if err := policy.Check(req); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *api.Client) (any, *cliutil.Meta, error) {
				resp, err := c.Raw(ctx, which2, req.Method, "/"+req.Path, req.Query, req.Body)
				if err != nil {
					return nil, nil, err
				}
				return rawapi.Data(resp.Body), nil, nil
			})
		},
	}

	f = rawapi.Bind(cmd.Flags())
	cmd.Flags().StringVar(&which, "api", "data", "호스트: data(youtube) | analytics(youtubeanalytics)")
	return cmd
}
