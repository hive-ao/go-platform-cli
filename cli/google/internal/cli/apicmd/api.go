// Package apicmd는 구글 REST API로 가는 범용 통로다. GET·HEAD는 그대로 나가고, POST·PUT·PATCH는
// 허용 목록(~/.config/hive-cli/allow.yaml)의 "api <METHOD>"가 있을 때만, DELETE는 열지 않는다(pkg/rawapi).
package apicmd

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// 값이 그대로 노출되는 GET 경로는 알려진 것이 없다.
var policy = rawapi.Policy{Bin: cliutil.BinName}

// NewCommand는 `api` 명령이다.
func NewCommand() *cobra.Command {
	var f *rawapi.Flags
	var which string
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "구글 REST API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `API 경로를 부르고 응답을 그대로 돌려준다(JSON이면 JSON, --agent면 data에).
--api로 대상을 고른다 (기본 gmail). 경로는 그 API의 기준 주소 뒤 부분이다
  gmail     https://gmail.googleapis.com/gmail/v1/         예: users/me/labels
  chat      https://chat.googleapis.com/v1/                예: spaces
  calendar  https://www.googleapis.com/calendar/v3/        예: users/me/calendarList
  drive     https://www.googleapis.com/drive/v3/           예: files -f pageSize=5
  keep      https://keep.googleapis.com/v1/                예: notes
  docs      https://docs.googleapis.com/v1/                예: documents/<ID>
  sheets    https://sheets.googleapis.com/v4/              예: spreadsheets/<ID>
  slides    https://slides.googleapis.com/v1/              예: presentations/<ID>
  tasks     https://tasks.googleapis.com/tasks/v1/         예: users/@me/lists
  contacts  https://people.googleapis.com/v1/              예: contactGroups
  forms     https://forms.googleapis.com/v1/               예: forms/<ID>
  meet      https://meet.googleapis.com/v2/                예: conferenceRecords
  searchconsole  https://www.googleapis.com/webmasters/v3/  예: sites
  ads       https://googleads.googleapis.com/v26/     예: customers:listAccessibleCustomers (GET·HEAD만)
-f key=value는 쿼리 문자열, -X로 메서드를 고른다(기본 GET).
POST·PUT·PATCH는 allow.yaml의 google-cli에 "api POST"처럼 사람이 적어 둔 메서드만 보내고 본문은 --input <파일|->로 준다.
DELETE는 allow.yaml로도 열리지 않는다. ads는 GET·HEAD 밖의 어떤 메서드도 열리지 않는다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			api, err := google.ParseAPI(which)
			if err != nil {
				return cliutil.Args("--api: %v", err)
			}
			req, err := f.Parse(args[0], cmd.InOrStdin())
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			// 광고는 허용 목록이 열려 있어도 쓰기 메서드를 보내지 않는다.
			if api == google.Ads && !rawapi.IsRead(req.Method) {
				return &rawapi.BlockedError{Msg: cliutil.BinName + " api --api ads는 GET·HEAD만 됩니다 — 광고는 조회만 합니다(조회문은 `ads query`)"}
			}
			if err := policy.Check(req); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				resp, err := c.Raw(ctx, api, req.Method, req.Path, req.Query, req.Body)
				if err != nil {
					return nil, nil, err
				}
				return rawapi.Data(resp.Body), nil, nil
			})
		},
	}
	f = rawapi.Bind(cmd.Flags())
	cmd.Flags().StringVar(&which, "api", "gmail", "대상 API: gmail | chat | calendar | drive | keep | docs | sheets | slides | tasks | contacts | forms | meet | searchconsole | ads")
	return cmd
}
