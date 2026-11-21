// @author Seok Kyun. Choi.
// @since 2026-10-10
package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "URL·토큰·배포형·조직을 입력받아 프로필로 저장한다",
		Long: `--profile로 고른 프로필(기본 default)을 설정 파일에 저장한다. 다른 프로필은 보존한다.
플래그를 하나도 주지 않으면 대화형으로 묻고, 하나라도 주면 프롬프트 없이 저장한다.
설정 파일에는 토큰이 들어가므로 권한 600으로 만든다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			f := cmd.Flags()
			path, err := config.ResolvePath(f)
			if err != nil {
				return err
			}
			name, _ := f.GetString("profile")
			if name == "" {
				name = config.DefaultProfile
			}

			p := config.Profile{}
			p.URL, _ = f.GetString("url")
			p.Type, _ = f.GetString("type")
			p.Organization, _ = f.GetString("organization")
			p.Token, _ = f.GetString("token")

			if !f.Changed("url") && !f.Changed("type") && !f.Changed("organization") && !f.Changed("token") {
				in := cmd.InOrStdin()
				if !isInteractive(in) {
					return fmt.Errorf("--url/--token 등을 지정하거나 대화형 터미널에서 실행해야 합니다")
				}
				r := bufio.NewReader(in)
				out := cmd.OutOrStdout()
				if p.URL, err = prompt(r, out, "SonarQube URL (예: http://localhost:9000, https://sonarcloud.io): "); err != nil {
					return err
				}
				if p.Type, err = prompt(r, out, "배포형 server|cloud (비우면 URL로 판별): "); err != nil {
					return err
				}
				if p.Type == "cloud" || strings.Contains(p.URL, "sonarcloud.io") || strings.Contains(p.URL, "sonarqube.us") {
					if p.Organization, err = prompt(r, out, "조직 키 (Cloud 필수): "); err != nil {
						return err
					}
				}
				if p.Token, err = prompt(r, out, "토큰 (My Account › Security, 입력이 화면에 보입니다): "); err != nil {
					return err
				}
			}

			if err := config.SaveProfile(path, name, p); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "프로필 %q 저장됨: %s\n", name, path)
			return nil
		},
	}

	cmd.Flags().String("token", "", "사용자 토큰 (생략 시 프롬프트)")
	return cmd
}

// isInteractive reports whether in is a terminal that can be prompted.
func isInteractive(in io.Reader) bool {
	f, ok := in.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// prompt reads one trimmed line from reader after printing label.
func prompt(reader *bufio.Reader, out io.Writer, label string) (string, error) {
	fmt.Fprint(out, label)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	return strings.TrimSpace(line), nil
}
