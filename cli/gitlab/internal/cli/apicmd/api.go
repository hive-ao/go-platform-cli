// Package apicmd is the raw escape hatch to the GitLab REST API (v4). GET and
// HEAD go through except the value-exposure paths; POST·PUT·PATCH need
// "api <METHOD>" in the allow file; DELETE is never sent (pkg/rawapi).
package apicmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// policy blocks the GETs that return secret values: CI variables come back in
// plain text and trigger tokens are the credential itself.
var policy = rawapi.Policy{
	Bin:    cliutil.BinName,
	Prefix: "api/v4",
	Blocked: []rawapi.Rule{
		{Pattern: "projects/*/variables", Reason: "CI 변수 값이 평문으로 온다"},
		{Pattern: "projects/*/variables/*", Reason: "CI 변수 값이 평문으로 온다"},
		{Pattern: "groups/*/variables", Reason: "CI 변수 값이 평문으로 온다"},
		{Pattern: "groups/*/variables/*", Reason: "CI 변수 값이 평문으로 온다"},
		{Pattern: "admin/ci/variables", Reason: "CI 변수 값이 평문으로 온다"},
		{Pattern: "admin/ci/variables/*", Reason: "CI 변수 값이 평문으로 온다"},
		{Pattern: "projects/*/triggers", Reason: "트리거 토큰이 온다"},
		{Pattern: "projects/*/triggers/*", Reason: "트리거 토큰이 온다"},
		{Pattern: "projects/*/pipeline_schedules/*", Reason: "스케줄 변수 값이 평문으로 온다"},
		{Pattern: "projects/*/pipeline_schedules/*/variables", Reason: "스케줄 변수 값이 평문으로 온다"},
		{Pattern: "projects/*/pipeline_schedules/*/variables/*", Reason: "스케줄 변수 값이 평문으로 온다"},
		{Pattern: "projects/*/pipelines/*/variables", Reason: "파이프라인 변수 값이 평문으로 온다"},
		{Pattern: "projects/*/terraform/state/*", Reason: "terraform state에 비밀이 평문으로 들어 있다"},
		{Pattern: "projects/*/terraform/state/*/versions/*", Reason: "terraform state에 비밀이 평문으로 들어 있다"},
		{Pattern: "projects/*/secure_files/*/download", Reason: "보안 파일 내용이 그대로 온다"},
	},
}

// NewCommand returns the `api` command.
func NewCommand() *cobra.Command {
	var f *rawapi.Flags
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "GitLab REST API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `GitLab REST API v4 경로(/api/v4 뒤, 예: projects/group%2Frepo/pipelines)를 부르고 응답을 그대로 돌려준다
(JSON이면 JSON, --agent면 data에). 경로 앞 /는 있어도 없어도 된다. 프로젝트 경로는 group%2Frepo처럼 인코딩한다.
-f key=value는 쿼리 문자열이다. --paginate는 GET의 배열 응답을 모든 페이지에서 모아 하나로 돌려준다.
-X로 메서드를 고른다(기본 GET). POST·PUT·PATCH는 ~/.config/hive-cli/allow.yaml의 gitlab-cli에 "api POST"처럼
사람이 적어 둔 메서드만 보내고, 본문은 --input <파일|->로 준다. DELETE는 allow.yaml로도 열리지 않는다.
CI 변수(projects·groups·admin/ci의 variables)·projects/*/triggers·스케줄 변수(pipeline_schedules/*)·파이프라인 변수(pipelines/*/variables)·terraform state(projects/*/terraform/state/*)·
보안 파일 내려받기(projects/*/secure_files/*/download)는
값이 노출되므로 GET도 막는다. 마지막 마디의 .json 접미도 같은 경로로 본다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := f.Parse(args[0], cmd.InOrStdin())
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
			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			var body any
			if req.Body != nil {
				body = json.RawMessage(req.Body)
			}
			var all []json.RawMessage
			for {
				hr, err := client.NewRequest(req.Method, req.Path, body, nil)
				if err != nil {
					return err
				}
				hr.URL.RawQuery = req.Query.Encode()
				var raw json.RawMessage
				resp, err := client.Do(hr, &raw)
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
				req.Query.Set("page", fmt.Sprint(resp.NextPage))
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
