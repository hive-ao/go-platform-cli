// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// Environment variables config init reads the keys from. They are input to
// config init only; other commands never read them.
const (
	accessKeyEnv = "AWS_RO_CLI_ACCESS_KEY_ID"
	secretKeyEnv = "AWS_RO_CLI_SECRET_ACCESS_KEY"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init [--profile NAME] [--region REGION]",
		Short: "프로필의 액세스 키·시크릿 키·리전을 설정 파일에 저장한다",
		Long: `프로필(기본 "default")의 access_key_id·secret_access_key·region을 ~/.aws-ro-cli/config.yaml
(권한 600, --config로 바꿈)에 저장한다. 그 프로필만 쓰고 다른 프로필과 default.profile은 그대로 둔다
(default.profile이 없을 때만 "default"로 채운다).

키는 플래그로 받지 않는다(셸 기록·프로세스 목록에 남는다) — 환경변수 AWS_RO_CLI_ACCESS_KEY_ID·
AWS_RO_CLI_SECRET_ACCESS_KEY로 넘기거나, 비어 있으면 대화형 프롬프트(입력이 보이지 않는다)로 받는다.
--region을 생략하면 프로필의 기존 리전을 두고, 그것도 없으면 ap-northeast-2로 쓴다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			fl := cmd.Flags()
			path, err := config.ResolvePath(fl)
			if err != nil {
				return err
			}
			name, _ := fl.GetString("profile")
			if name = strings.TrimSpace(name); name == "" {
				name = config.DefaultProfile
			}
			region, _ := fl.GetString("region")
			if region == "" {
				cfg, err := config.Load(path)
				if err != nil {
					return err
				}
				if p := cfg.Profiles[name]; p == nil || strings.TrimSpace(p.Region) == "" {
					region = config.DefaultRegion
				}
			}

			accessKey := strings.TrimSpace(os.Getenv(accessKeyEnv))
			secretKey := strings.TrimSpace(os.Getenv(secretKeyEnv))
			if accessKey == "" || secretKey == "" {
				f, ok := cmd.InOrStdin().(*os.File)
				if !ok || !term.IsTerminal(int(f.Fd())) {
					return fmt.Errorf("대화형 터미널에서 실행하거나 %s·%s 환경변수로 키를 넘겨야 합니다", accessKeyEnv, secretKeyEnv)
				}
				if accessKey == "" {
					if accessKey, err = readHidden(cmd, f, fmt.Sprintf("프로필 %q의 액세스 키 ID (입력이 보이지 않음): ", name)); err != nil {
						return err
					}
				}
				if secretKey == "" {
					if secretKey, err = readHidden(cmd, f, fmt.Sprintf("프로필 %q의 시크릿 액세스 키 (입력이 보이지 않음): ", name)); err != nil {
						return err
					}
				}
			}
			if accessKey == "" || secretKey == "" {
				return errors.New("액세스 키 ID와 시크릿 액세스 키가 모두 필요합니다")
			}

			p := config.Profile{AccessKeyID: accessKey, SecretAccessKey: secretKey, Region: region}
			if err := config.SaveProfile(path, name, p); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "프로필 %q 저장됨: %s\n", name, path)
			return nil
		},
	}
}

// readHidden prints label and reads one line from the terminal without echo.
func readHidden(cmd *cobra.Command, f *os.File, label string) (string, error) {
	fmt.Fprint(cmd.OutOrStdout(), label)
	b, err := term.ReadPassword(int(f.Fd()))
	fmt.Fprintln(cmd.OutOrStdout())
	if err != nil {
		return "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	return strings.TrimSpace(string(b)), nil
}
