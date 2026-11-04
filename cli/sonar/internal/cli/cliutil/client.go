// @author Seok Kyun. Choi.
// @since 2026-10-10
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/config"
)

// Connect loads the config from flags and builds the SDK client in one
// step — every command in this CLI needs exactly this pair. A missing URL,
// an unknown type, or a cloud profile without organization is reported as
// *ArgError before any request is made.
func Connect(flagsOwner *cobra.Command) (*config.Config, *sonarqube.Client, error) {
	cfg, err := config.Load(flagsOwner.Flags())
	if err != nil {
		return nil, nil, err
	}
	p := cfg.Profile
	if p.URL == "" {
		return nil, nil, &ArgError{Err: fmt.Errorf("프로필 %q에 url이 없습니다 — 'sonar-cli config init' 또는 SONAR_CLI_URL로 지정하세요", cfg.ProfileName)}
	}

	client, err := sonarqube.New(sonarqube.Options{
		URL:          p.URL,
		Token:        p.Token,
		Type:         sonarqube.Type(p.Type),
		Organization: p.Organization,
		Timeout:      time.Duration(p.Timeout) * time.Second,
	})
	if err != nil {
		if errors.Is(err, sonarqube.ErrOrganizationRequired) {
			err = fmt.Errorf("프로필 %q: type이 cloud이면 organization(조직 키)이 필요합니다: %w", cfg.ProfileName, err)
		}
		return nil, nil, &ArgError{Err: err}
	}
	return cfg, client, nil
}

// Timeout derives a context bounded by the profile timeout.
func Timeout(cfg *config.Config) (context.Context, context.CancelFunc) {
	d := time.Duration(cfg.Profile.Timeout) * time.Second
	if d <= 0 {
		d = 30 * time.Second
	}
	return context.WithTimeout(context.Background(), d)
}

// Run is the shared body of every lookup command: connect, bound the
// context, call fn and render its result.
func Run(cmd *cobra.Command, fn func(ctx context.Context, c *sonarqube.Client) (data any, meta *Meta, err error)) error {
	cfg, client, err := Connect(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := Timeout(cfg)
	defer cancel()

	data, meta, err := fn(ctx, client)
	if err != nil {
		return err
	}
	return WriteResult(cmd.OutOrStdout(), cfg, data, meta)
}

// Scope reads --branch/--pull-request.
func Scope(cmd *cobra.Command) sonarqube.Scope {
	b, _ := cmd.Flags().GetString("branch")
	pr, _ := cmd.Flags().GetString("pull-request")
	return sonarqube.Scope{Branch: b, PullRequest: pr}
}

// AddScopeFlags registers --branch/--pull-request.
func AddScopeFlags(cmd *cobra.Command) {
	cmd.Flags().String("branch", "", "브랜치 (비면 기본 브랜치)")
	cmd.Flags().String("pull-request", "", "풀 리퀘스트 번호 (--branch와 함께 쓰지 않는다)")
}
