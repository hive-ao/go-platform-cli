// @author Seok Kyun. Choi.
// @since 2026-08-23
package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Slack 봇 토큰을 입력받아 설정 파일의 선택된 프로필에 저장한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}

			profile, err := config.ActiveName(cmd.Flags())
			if err != nil {
				return err
			}

			botToken, _ := cmd.Flags().GetString("bot-token")

			if botToken == "" {
				in := cmd.InOrStdin()
				if !isInteractive(in) {
					return fmt.Errorf("--bot-token을 지정하거나 대화형 터미널에서 실행해야 합니다")
				}
				botToken, err = promptBotToken(in, cmd.OutOrStdout())
				if err != nil {
					return err
				}
			}

			if err := config.SaveDefault(path, profile, botToken); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "설정 저장됨: %s (프로필 %s)\n", path, profile)
			return nil
		},
	}

	cmd.Flags().String("bot-token", "", "Slack 봇 토큰 (xoxb-..., 생략 시 프롬프트, 입력 값은 화면에 표시되지 않음)")

	return cmd
}

// isInteractive reports whether in is a terminal that can be prompted.
func isInteractive(in io.Reader) bool {
	f, ok := in.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// promptBotToken reads a bot token from in without echoing it, prompting
// on out.
func promptBotToken(in io.Reader, out io.Writer) (string, error) {
	fmt.Fprint(out, "Slack 봇 토큰 (xoxb-...): ")
	if f, ok := in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(out)
		if err != nil {
			return "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
		}
		token := strings.TrimSpace(string(b))
		if token == "" {
			return "", fmt.Errorf("토큰이 비어 있습니다")
		}
		return token, nil
	}

	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	token := strings.TrimSpace(line)
	if token == "" {
		return "", fmt.Errorf("토큰이 비어 있습니다")
	}
	return token, nil
}
