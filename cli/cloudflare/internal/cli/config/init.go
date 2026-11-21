// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init [--profile NAME] [--account-id ID]",
		Short: "프로필의 API 토큰·계정 ID를 입력받아 설정 파일에 저장한다",
		Long: `프로필(기본 "default")의 API 토큰과 계정 ID를 ~/.cloudflare-cli/config.yaml(권한 600)에 저장한다.
토큰은 플래그로 받지 않는다(셸 기록에 남는다) — 대화형 프롬프트(입력이 보이지 않는다) 또는
CLOUDFLARE_CLI_API_TOKEN 환경변수로 넘긴다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}
			name, _ := cmd.Flags().GetString("profile")
			if name == "" {
				name = config.DefaultProfile
			}
			accountID, _ := cmd.Flags().GetString("account-id")
			token := strings.TrimSpace(os.Getenv("CLOUDFLARE_CLI_API_TOKEN"))

			if token == "" {
				in := cmd.InOrStdin()
				f, ok := in.(*os.File)
				if !ok || !term.IsTerminal(int(f.Fd())) {
					return fmt.Errorf("대화형 터미널에서 실행하거나 CLOUDFLARE_CLI_API_TOKEN 환경변수로 토큰을 넘겨야 합니다")
				}
				fmt.Fprintf(cmd.OutOrStdout(), "프로필 %q의 Cloudflare API 토큰 (입력이 보이지 않음): ", name)
				b, err := term.ReadPassword(int(f.Fd()))
				fmt.Fprintln(cmd.OutOrStdout())
				if err != nil {
					return fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
				}
				token = strings.TrimSpace(string(b))
				if !cmd.Flags().Changed("account-id") {
					accountID, err = prompt(bufio.NewReader(in), cmd.OutOrStdout(), "계정 ID (비워도 됨 — 토큰이 계정 하나만 보면 자동): ")
					if err != nil {
						return err
					}
				}
			}
			if token == "" {
				return fmt.Errorf("API 토큰이 비어 있습니다")
			}

			if err := config.SaveProfile(path, name, token, accountID); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "프로필 %q 저장됨: %s\n", name, path)
			return nil
		},
	}
	cmd.Flags().String("account-id", "", "계정 ID (생략 시 프롬프트)")
	return cmd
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
