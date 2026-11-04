// @author Seok Kyun. Choi.
// @since 2026-08-23
package alert

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

// newPolicyCmd returns the `policy` command with its view subcommand.
func newPolicyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "policy",
		Short: "알림 라우팅 정책을 조회한다",
	}

	cmd.AddCommand(newPolicyViewCmd())

	return cmd
}

// policyResult is the human/JSON/YAML view of `alert policy view`. Policy
// is decoded into a generic value (like Dashboard.Model) so json.RawMessage
// — which yaml.v3 would base64-encode — never leaks into the output path.
type policyResult struct {
	Policy any `json:"policy" yaml:"policy"`
}

func newPolicyResult(raw json.RawMessage) (policyResult, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return policyResult{}, fmt.Errorf("알림 라우팅 정책을 파싱할 수 없습니다: %w", err)
	}
	return policyResult{Policy: v}, nil
}

// String renders policyResult for human-mode output (used via fmt's %v).
// The tree is usually small enough to read directly, unlike a dashboard
// model, so this pretty-prints it rather than pointing to --json.
func (r policyResult) String() string {
	b, err := json.MarshalIndent(r.Policy, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", r.Policy)
	}
	return string(b)
}

func newPolicyViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view",
		Short: "알림 라우팅 정책 트리를 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			raw, err := client.GetNotificationPolicyTree()
			if err != nil {
				return err
			}

			result, err := newPolicyResult(raw)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}
}
