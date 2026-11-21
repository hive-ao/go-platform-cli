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

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "OAuth 클라이언트 파일 경로와 기본 프로필을 입력받아 설정 파일에 저장한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}

			secret, _ := cmd.Flags().GetString("client-secret-file")
			profile, _ := cmd.Flags().GetString("profile")

			if !cmd.Flags().Changed("client-secret-file") && !cmd.Flags().Changed("profile") {
				in := cmd.InOrStdin()
				if !isInteractive(in) {
					return cliutil.Args("--client-secret-file/--profile을 지정하거나 대화형 터미널에서 실행해야 합니다")
				}
				reader := bufio.NewReader(in)
				out := cmd.OutOrStdout()
				secret, err = prompt(reader, out, "OAuth 클라이언트 JSON 경로 (비우면 ~/.youtube-cli/client_secret.json): ")
				if err != nil {
					return err
				}
				profile, err = prompt(reader, out, "기본 프로필 이름 (비우면 default): ")
				if err != nil {
					return err
				}
			}
			if profile != "" {
				if _, err := (&config.Config{Default: config.Default{Profile: profile}}).ResolveProfile(); err != nil {
					return &cliutil.ArgError{Err: err}
				}
			}

			if err := config.SaveDefault(path, secret, profile); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "설정 저장됨: %s\n", path)
			return nil
		},
	}

	cmd.Flags().String("client-secret-file", "", "OAuth 클라이언트 JSON 경로 (생략 시 프롬프트)")
	cmd.Flags().String("profile", "", "기본 프로필 이름 (생략 시 프롬프트)")

	return cmd
}

// isInteractive reports whether in is a terminal that can be prompted.
func isInteractive(in io.Reader) bool {
	f, ok := in.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// prompt reads one trimmed line from reader after printing label. The path
// is not a secret, so input is echoed.
func prompt(reader *bufio.Reader, out io.Writer, label string) (string, error) {
	fmt.Fprint(out, label)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	return strings.TrimSpace(line), nil
}
