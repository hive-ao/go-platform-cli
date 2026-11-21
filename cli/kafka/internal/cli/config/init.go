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

	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Kafka bootstrap 서버 주소를 입력받아 설정 파일에 저장한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}

			servers, _ := cmd.Flags().GetStringSlice("bootstrap-servers")
			clientID, _ := cmd.Flags().GetString("client-id")

			if len(servers) == 0 {
				in := cmd.InOrStdin()
				if !isInteractive(in) {
					return fmt.Errorf("--bootstrap-servers를 지정하거나 대화형 터미널에서 실행해야 합니다")
				}
				servers, err = promptBootstrapServers(in, cmd.OutOrStdout())
				if err != nil {
					return err
				}
			}

			if err := config.SaveDefault(path, servers, clientID); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "설정 저장됨: %s\n", path)
			return nil
		},
	}

	cmd.Flags().StringSlice("bootstrap-servers", nil, "Kafka bootstrap 서버 주소, 쉼표 구분 (예: localhost:9092) (생략 시 프롬프트)")
	cmd.Flags().String("client-id", "", "클라이언트 ID (생략 가능)")

	return cmd
}

// isInteractive reports whether in is a terminal that can be prompted.
func isInteractive(in io.Reader) bool {
	f, ok := in.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// promptBootstrapServers reads a comma-separated bootstrap server list from
// in, prompting on out. Unlike grafana-cli's token prompt, there is no
// secret to mask here — bootstrap addresses are not credentials.
func promptBootstrapServers(in io.Reader, out io.Writer) ([]string, error) {
	fmt.Fprint(out, "Kafka bootstrap 서버 주소, 쉼표 구분 (예: localhost:9092): ")
	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}

	var servers []string
	for _, s := range strings.Split(line, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			servers = append(servers, s)
		}
	}
	if len(servers) == 0 {
		return nil, fmt.Errorf("bootstrap 서버 주소가 비어 있습니다")
	}
	return servers, nil
}
