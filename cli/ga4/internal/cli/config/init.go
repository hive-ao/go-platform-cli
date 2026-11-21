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

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "서비스 계정 키 경로와 기본 속성을 입력받아 설정 파일에 저장한다 (--profile이면 profiles.<이름>에)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}

			creds, _ := cmd.Flags().GetString("credentials-file")
			property, _ := cmd.Flags().GetString("property")

			if !cmd.Flags().Changed("credentials-file") && !cmd.Flags().Changed("property") {
				in := cmd.InOrStdin()
				if !isInteractive(in) {
					return fmt.Errorf("--credentials-file/--property를 지정하거나 대화형 터미널에서 실행해야 합니다")
				}
				reader := bufio.NewReader(in)
				out := cmd.OutOrStdout()
				creds, err = prompt(reader, out, "서비스 계정 JSON 키 경로 (비우면 Application Default Credentials): ")
				if err != nil {
					return err
				}
				property, err = prompt(reader, out, "기본 GA4 속성 ID (예: 123456789, 비워도 됨): ")
				if err != nil {
					return err
				}
			}

			name, _ := cmd.Flags().GetString("profile")
			if err := config.SaveProfile(path, name, creds, property); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "설정 저장됨: %s\n", path)
			return nil
		},
	}

	cmd.Flags().String("credentials-file", "", "서비스 계정 JSON 키 경로 (생략 시 프롬프트)")
	cmd.Flags().String("property", "", "기본 GA4 속성 ID (생략 시 프롬프트)")

	return cmd
}

// isInteractive reports whether in is a terminal that can be prompted.
func isInteractive(in io.Reader) bool {
	f, ok := in.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// prompt reads one trimmed line from reader after printing label. The key
// path is not a secret, so input is echoed.
func prompt(reader *bufio.Reader, out io.Writer, label string) (string, error) {
	fmt.Fprint(out, label)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	return strings.TrimSpace(line), nil
}
