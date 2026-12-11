// @author Seok Kyun. Choi.
// @since 2026-12-11
package comment

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// deleteHTTP는 삭제 호출에 쓰는 HTTP 클라이언트다(테스트가 바꾼다).
var deleteHTTP = &http.Client{Timeout: 30 * time.Second}

type deleteResult struct {
	ID      string `json:"id" yaml:"id"`
	Deleted bool   `json:"deleted" yaml:"deleted"`
}

// String renders deleteResult for human-mode output.
func (r deleteResult) String() string {
	return "삭제됨: " + r.ID
}

// logIDPattern은 두레이 댓글(log) id 모양(숫자만, 예: 4484997260246095613)이다.
var logIDPattern = regexp.MustCompile(`^[0-9]+$`)

// deleteComment는 업무 댓글을 지운다(DELETE …/posts/{post-id}/logs/{log-id}).
// SDK에는 삭제 메서드를 두지 않으므로(정책) 허용 목록으로 연 이 명령만 직접 부른다.
func deleteComment(host, token, projectID, postID, logID string) error {
	u := strings.TrimRight(host, "/") + "/project/v1/projects/" + url.PathEscape(projectID) +
		"/posts/" + url.PathEscape(postID) + "/logs/" + url.PathEscape(logID)
	req, err := http.NewRequest(http.MethodDelete, u, nil)
	if err != nil {
		return fmt.Errorf("delete post comment: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+token)
	resp, err := deleteHTTP.Do(req)
	if err != nil {
		return fmt.Errorf("delete post comment: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		e := &dooray.APIError{Method: req.Method, URL: u, StatusCode: resp.StatusCode, Body: body}
		return fmt.Errorf("delete post comment: %w", e)
	}
	return nil
}

func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <number|id> <log-id>",
		Short: "업무 댓글을 지운다 — 되돌릴 수 없어 허용 목록(post comment delete)이 있어야 한다",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "지운 댓글은 되돌릴 수 없습니다"); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}
			logID := args[1]
			if !logIDPattern.MatchString(logID) {
				return fmt.Errorf("댓글 ID(log-id)는 숫자여야 합니다: %s", logID)
			}

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				fmt.Fprintf(cmd.ErrOrStderr(), "업무 %s의 댓글 %s을(를) 지웁니다. 되돌릴 수 없습니다. 계속할까요? [y/N] ", args[0], logID)
				line, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
					return fmt.Errorf("취소했습니다")
				}
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}
			postID, _, err := dooray.ResolvePost(client, info.ID, project, args[0])
			if err != nil {
				return err
			}
			if err := deleteComment(cfg.Dooray.Host, cfg.Dooray.Token, info.ID, postID, logID); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, deleteResult{ID: logID, Deleted: true}, nil)
		},
	}
	cmd.Flags().BoolP("yes", "y", false, "확인 프롬프트를 건너뛴다")
	return cmd
}
