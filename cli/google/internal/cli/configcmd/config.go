// @author Seok Kyun. Choi.
// @since 2026-12-10
package configcmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `config` 명령(show)이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "설정을 보여 준다"}
	cmd.AddCommand(newShowCmd())
	return cmd
}

type showResult struct {
	ConfigSource     string            `json:"configSource"`
	Profile          string            `json:"profile"`
	ClientID         string            `json:"clientId,omitempty"`
	ClientSecret     string            `json:"clientSecret"`
	ClientSecretFile string            `json:"clientSecretFile,omitempty"`
	BuiltinClient    bool              `json:"builtinClient"`
	RefreshToken     string            `json:"refreshToken"`
	TokenFile        string            `json:"tokenFile"`
	Timeout          int               `json:"timeout"`
	Scopes           map[string]string `json:"scopes"`
	OutputFormat     string            `json:"outputFormat"`
}

func mask(s string) string {
	if s == "" {
		return "(없음)"
	}
	return "(설정됨)"
}

func newShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "합쳐진 설정을 보여 준다 (비밀 값은 내용 없이 설정 여부만, 네트워크를 쓰지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			profile, err := cfg.ResolveProfile()
			if err != nil {
				return cliutil.Args("%v", err)
			}
			tokenPath, err := cfg.TokenPath()
			if err != nil {
				return err
			}
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}
			src := "file:" + path
			if configsrc.Active(config.ConfigDataEnv) {
				src = "env:" + config.ConfigDataEnv
			}
			scopes := map[string]string{}
			if prof, err := cfg.LoginProfile(nil, cfg.Default.BuiltinClient); err == nil {
				for s, l := range prof {
					scopes[string(s)] = string(l)
				}
			}
			res := showResult{
				ConfigSource: src, Profile: profile, ClientID: cfg.Default.ClientID, ClientSecret: mask(cfg.Default.ClientSecret),
				ClientSecretFile: cfg.Default.ClientSecretFile, BuiltinClient: cfg.Default.BuiltinClient, RefreshToken: mask(cfg.Default.RefreshToken), TokenFile: tokenPath,
				Timeout: cfg.Default.Timeout, Scopes: scopes, OutputFormat: cfg.Output.Format,
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"CONFIG", res.ConfigSource, "PROFILE", res.Profile, "CLIENT_ID", res.ClientID, "CLIENT_SECRET", res.ClientSecret,
				"CLIENT_SECRET_FILE", res.ClientSecretFile, "BUILTIN_CLIENT", fmt.Sprint(res.BuiltinClient), "REFRESH_TOKEN", res.RefreshToken, "TOKEN_FILE", res.TokenFile,
				"TIMEOUT", fmt.Sprint(res.Timeout), "SCOPES", fmt.Sprint(googleScopes(scopes))), nil)
		},
	}
}

func googleScopes(m map[string]string) string {
	out := ""
	for _, s := range google.Services {
		if l, ok := m[string(s)]; ok {
			if out != "" {
				out += ", "
			}
			out += string(s) + ":" + l
		}
	}
	return out
}
