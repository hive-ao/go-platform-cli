// @author Seok Kyun. Choi.
// @since 2026-11-04
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// Environment variables config init reads the secrets from. They are input to
// config init only; other commands never read them (the runtime override is
// DOORAY_CLI_TOKEN).
const (
	initTokenEnv      = "DOORAY_CLI_INIT_TOKEN"
	initAdminTokenEnv = "DOORAY_CLI_INIT_ADMIN_TOKEN"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init [--profile NAME] [--host URL] [--web URL] [--admin-host URL]",
		Short: "연결 프로필(API 토큰)과 회사(테넌트)별 Admin 토큰을 설정 파일에 저장한다",
		Long: `프로필(기본 "default")의 host·token(·web)을 설정 파일(권한 600, --config로 바꿈)의
profiles.<이름>에 저장한다. Admin 토큰이 있으면 admins.<회사ID>에 저장한다 — 회사(두레이 조직)당 하나이고,
같은 회사의 모든 프로필이 함께 쓴다. 회사ID는 토큰의 ":" 앞부분이다.

다른 프로필·다른 회사의 Admin·다른 설정 키는 그대로 둔다. default.profile은 없을 때만 채운다.
profiles가 없는 옛 단일 파일(dooray.host/token)은 profiles.default로 옮기고
<설정 파일>.bak-<시각>으로 백업한다.

토큰은 플래그로 받지 않는다(셸 기록·프로세스 목록에 남는다) — 환경변수 ` + initTokenEnv + `·
` + initAdminTokenEnv + `(선택)로 넘기거나, 비어 있으면 대화형 프롬프트(입력이 보이지 않는다)로 받는다.
이미 토큰이 있는 프로필에 Admin만 다시 넣을 때는 ` + initTokenEnv + `를 생략한다.
--host를 생략하면 프로필의 기존 값, 없으면 ` + config.DefaultAPIHost + `를 쓴다.`,
		Args: cobra.NoArgs,
		RunE: runInit,
	}
	cmd.Flags().String("web", "", "웹 UI 베이스 URL (프로필에 저장)")
	cmd.Flags().String("admin-host", "", "Admin API 호스트 (회사 Admin에 저장, 기본 https://admin-api.dooray.com)")
	return cmd
}

func runInit(cmd *cobra.Command, args []string) error {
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
	in := config.SaveInput{Profile: name,
		Token:      strings.TrimSpace(os.Getenv(initTokenEnv)),
		AdminToken: strings.TrimSpace(os.Getenv(initAdminTokenEnv)),
	}
	in.Host, _ = fl.GetString("host")
	in.Web, _ = fl.GetString("web")
	in.AdminHost, _ = fl.GetString("admin-host")

	res, err := config.SaveProfile(path, in)
	if errors.Is(err, config.ErrTokenRequired) {
		f, ok := cmd.InOrStdin().(*os.File)
		if !ok || !term.IsTerminal(int(f.Fd())) {
			return fmt.Errorf("대화형 터미널에서 실행하거나 %s 환경변수로 API 토큰을 넘겨야 합니다", initTokenEnv)
		}
		if in.Token, err = readHidden(cmd, f, fmt.Sprintf("프로필 %q의 API 토큰 (입력이 보이지 않음): ", name)); err != nil {
			return err
		}
		if in.Token == "" {
			return config.ErrTokenRequired
		}
		if in.AdminToken == "" {
			if in.AdminToken, err = readHidden(cmd, f, "Admin 토큰 (선택, 건너뛰려면 Enter): "); err != nil {
				return err
			}
		}
		res, err = config.SaveProfile(path, in)
	}
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	if res.MigratedTo != "" {
		fmt.Fprintf(out, "옛 단일 설정을 profiles.default로 옮김 (백업: %s)\n", res.MigratedTo)
	}
	fmt.Fprintf(out, "프로필 %q 저장됨: %s\n", name, path)
	if res.AdminTenant != "" {
		fmt.Fprintf(out, "회사(테넌트) %q Admin 저장됨\n", res.AdminTenant)
	}
	return nil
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
