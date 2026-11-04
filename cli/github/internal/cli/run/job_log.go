// @author Seok Kyun. Choi.
// @since 2026-07-22
package run

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newJobLogCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "log <job-id>",
		Short: "job 로그를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			jobID, err := parseID("job ID", args[0])
			if err != nil {
				return err
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			logURL, err := api.GetWorkflowJobLogsURL(cmd.Context(), client, owner, name, jobID)
			if err != nil {
				return err
			}

			content, err := fetchLogContent(cmd.Context(), logURL.String())
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, jobLogResult{JobID: jobID, Content: content}, nil)
		},
	}
}

// fetchLogContent GETs the presigned log URL returned by
// api.GetWorkflowJobLogsURL and returns its body as text. The URL requires
// no further authentication (GitHub already signs it).
func fetchLogContent(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("로그 요청을 만들 수 없습니다: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("로그를 내려받을 수 없습니다: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("로그를 내려받을 수 없습니다: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("로그 응답을 읽을 수 없습니다: %w", err)
	}
	return string(body), nil
}
