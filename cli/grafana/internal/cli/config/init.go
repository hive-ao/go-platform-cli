// @author Seok Kyun. Choi.
// @since 2026-07-19
package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Grafana 호스트·토큰을 입력받아 설정 파일에 저장한다 (--profile이면 그 프로필에)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}

			profile, err := config.SelectedProfile(cmd.Flags())
			if err != nil {
				return err
			}

			host, _ := cmd.Flags().GetString("host")
			token, _ := cmd.Flags().GetString("token")

			if host == "" || token == "" {
				in := cmd.InOrStdin()
				if !isInteractive(in) {
					return fmt.Errorf("--host/--token을 지정하거나 대화형 터미널에서 실행해야 합니다")
				}
				host, token, err = promptCredentials(in, cmd.OutOrStdout(), host, token)
				if err != nil {
					return err
				}
			}

			if err := config.SaveProfile(path, profile, host, token); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "설정 저장됨: %s (프로필 %s)\n", path, profile)
			return nil
		},
	}

	cmd.Flags().String("host", "", "Grafana 호스트 URL (생략 시 프롬프트)")
	cmd.Flags().String("token", "", "서비스 계정 토큰 (생략 시 프롬프트, 입력 값은 화면에 표시되지 않음)")

	return cmd
}

// isInteractive reports whether in is a terminal that can be prompted.
func isInteractive(in io.Reader) bool {
	f, ok := in.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// promptCredentials fills in host/token that were not given via flag,
// prompting on out and reading from in. Token input is not echoed.
func promptCredentials(in io.Reader, out io.Writer, host, token string) (string, string, error) {
	reader := bufio.NewReader(in)

	if host == "" {
		fmt.Fprint(out, "Grafana 호스트 URL (예: https://grafana.example.com): ")
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return "", "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
		}
		host = strings.TrimSpace(line)
	}

	if token == "" {
		fmt.Fprint(out, "서비스 계정 토큰: ")
		if f, ok := in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
			b, err := term.ReadPassword(int(f.Fd()))
			fmt.Fprintln(out)
			if err != nil {
				return "", "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
			}
			token = strings.TrimSpace(string(b))
		} else {
			line, err := reader.ReadString('\n')
			if err != nil && err != io.EOF {
				return "", "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
			}
			token = strings.TrimSpace(line)
		}
	}

	if host == "" {
		return "", "", fmt.Errorf("호스트 URL이 비어 있습니다")
	}
	if token == "" {
		return "", "", fmt.Errorf("토큰이 비어 있습니다")
	}

	return host, token, nil
}
