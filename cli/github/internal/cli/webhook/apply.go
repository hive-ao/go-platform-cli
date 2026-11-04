// @author Seok Kyun. Choi.
// @since 2026-07-12
package webhook

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newApplyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply",
		Short: "config의 repo.webhooks(또는 --url로 지정한 단일 webhook)를 저장소에 등록한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}

			hooks, err := resolveWebhooks(cmd.Flags(), cfg)
			if err != nil {
				return err
			}
			if len(hooks) == 0 {
				return fmt.Errorf("등록할 webhook이 없습니다 (config의 repo.webhooks 또는 --url 플래그를 지정하세요)")
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			if err := api.ApplyWebhooks(cmd.Context(), client, owner, name, hooks); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, fmt.Sprintf("%s/%s에 webhook %d개를 적용했습니다 (URL 기준 중복은 스킵)", owner, name, len(hooks)), nil)
		},
	}

	cmd.Flags().String("url", "", "단일 webhook을 지정할 때 사용 (config의 repo.webhooks 대신 이 webhook 하나만 적용)")
	cmd.Flags().String("secret", "", "webhook secret (--url과 함께 사용)")
	cmd.Flags().String("content-type", "json", "json | form (--url과 함께 사용)")
	cmd.Flags().StringSlice("events", []string{"push"}, "이벤트 목록, 쉼표 구분 (--url과 함께 사용)")

	return cmd
}

// resolveWebhooks returns the webhook set to apply: a single webhook built
// from --url (and its sibling flags) when given, otherwise config.Repo.Webhooks.
func resolveWebhooks(flags *pflag.FlagSet, cfg *config.Config) ([]api.WebhookInput, error) {
	if url, _ := flags.GetString("url"); url != "" {
		secret, _ := flags.GetString("secret")
		contentType, _ := flags.GetString("content-type")
		events, _ := flags.GetStringSlice("events")

		return []api.WebhookInput{{
			URL:         url,
			SecretToken: secret,
			ContentType: contentType,
			Events:      events,
			Active:      true,
		}}, nil
	}

	hooks := make([]api.WebhookInput, len(cfg.Repo.Webhooks))
	for i, h := range cfg.Repo.Webhooks {
		hooks[i] = api.WebhookInput{
			URL:         h.URL,
			SecretToken: h.Secret,
			ContentType: h.ContentType,
			Events:      h.Events,
			Active:      true,
		}
	}
	return hooks, nil
}
