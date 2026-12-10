// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package apicmd is the raw escape hatch to Microsoft Graph. GET and HEAD go
// through; POST·PUT·PATCH need "api <METHOD>" in the allow file; DELETE is
// never sent (pkg/rawapi).
package apicmd

import (
	"context"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// policy has no value-exposure paths: no Graph GET used here returns a secret.
var policy = rawapi.Policy{Bin: cliutil.BinName, Prefix: "v1.0"}

// NewCommand returns the `api` command.
func NewCommand() *cobra.Command {
	var f *rawapi.Flags
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "Microsoft Graph v1.0 REST API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `Graph 경로를 부르고 응답을 그대로 돌려준다(JSON이면 JSON, --agent면 data에).
경로는 /v1.0 뒤 부분이다(예: me/messages -f '$top=5').
-f key=value는 쿼리 문자열이다. -X로 메서드를 고른다(기본 GET).
POST·PUT·PATCH는 ~/.config/hive-cli/allow.yaml의 m365-cli에 "api POST"처럼 사람이 적어 둔
메서드만 보내고, 본문은 --input <파일|->로 준다. DELETE는 allow.yaml로도 열리지 않는다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := f.Parse(args[0], cmd.InOrStdin())
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			if err := policy.Check(req); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				resp, err := c.Raw(ctx, req.Method, strings.TrimPrefix(req.Path, "v1.0/"), req.Query, req.Body)
				if err != nil {
					return nil, nil, err
				}
				return rawapi.Data(resp.Body), nil, nil
			})
		},
	}
	f = rawapi.Bind(cmd.Flags())
	return cmd
}
