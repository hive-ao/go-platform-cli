// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package config is the `config` command.
package config

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/config"
)

// NewCommand returns the `config` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "m365-cli 설정을 관리한다"}
	cmd.AddCommand(newInitCmd(), newShowCmd())
	return cmd
}

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Azure 앱의 클라이언트 ID·테넌트·프로필을 설정 파일에 저장한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}
			id, _ := cmd.Flags().GetString("client-id")
			tenant, _ := cmd.Flags().GetString("tenant")
			profile, _ := cmd.Flags().GetString("profile")
			if id == "" && tenant == "" && profile == "" {
				return cliutil.Args("--client-id(필수)와 --tenant·--profile을 지정하세요")
			}
			if profile != "" {
				if _, err := (&config.Config{Default: config.Default{Profile: profile}}).ResolveProfile(); err != nil {
					return &cliutil.ArgError{Err: err}
				}
			}
			if err := config.SaveDefault(path, id, tenant, profile); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.Done("config init", "path", path), nil)
		},
	}
	return cmd
}

func newShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "적용되는 설정을 보여준다 (클라이언트 시크릿·리프레시 토큰은 가린다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			profile, _ := cfg.ResolveProfile()
			mask := func(s string) string {
				if s == "" {
					return ""
				}
				return "***"
			}
			res := map[string]any{
				"builtinClient": cfg.Default.BuiltinClient,
				"clientId":      cfg.Default.ClientID, "clientSecret": mask(cfg.Default.ClientSecret),
				"tenant": cfg.OAuthTenant(), "profile": profile, "timeout": cfg.Default.Timeout,
				"refreshToken": mask(cfg.Auth.RefreshToken), "configFromEnv": cfg.FromEnv,
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"CLIENT_ID", cfg.Default.ClientID, "TENANT", cfg.OAuthTenant(), "PROFILE", profile,
				"CONFIG_FROM_ENV", boolStr(cfg.FromEnv)), nil)
		},
	}
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
