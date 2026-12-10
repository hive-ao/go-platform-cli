// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"context"
	"fmt"
	"net/url"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// DeleteSpec은 허용 목록으로만 열리는 삭제 명령 하나의 정의다.
type DeleteSpec struct {
	Use, Short string
	// Reason은 막혔을 때 보여 줄 한 줄(왜 되돌릴 수 없나)이다.
	Reason string
	// Prompt는 확인 프롬프트 글이다. %s에 대상(경로)이 들어간다.
	Prompt string
	API    google.API
	Args   cobra.PositionalArgs
	// Path는 인자에서 API 경로를 만든다. 형식이 틀리면 오류를 돌려준다.
	Path func(args []string) (string, error)
	// PathCmd는 플래그까지 봐야 경로가 정해질 때 Path 대신 쓴다. Setup으로 그 플래그를 선언한다.
	PathCmd func(cmd *cobra.Command, args []string) (string, error)
	Setup   func(cmd *cobra.Command)
	Query   url.Values
}

// NewDelete는 DeleteSpec으로 삭제 명령을 만든다. 클라이언트에는 Delete 메서드가 없어 Raw로 DELETE를 보낸다.
// 순서: 허용 목록 → 인자 검사 → 확인(--yes·--agent면 생략) → 호출.
func NewDelete(s DeleteSpec) *cobra.Command {
	cmd := &cobra.Command{
		Use:   s.Use,
		Short: s.Short + " (되돌릴 수 없다 — 허용 목록에 사람이 넣어야 열린다)",
		Args:  s.Args,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := Guard(cmd, s.Reason); err != nil {
				return err
			}
			var path string
			var err error
			if s.PathCmd != nil {
				path, err = s.PathCmd(cmd, args)
			} else {
				path, err = s.Path(args)
			}
			if err != nil {
				return &ArgError{Err: err}
			}
			if err := ConfirmDelete(cmd, fmt.Sprintf(s.Prompt, path)); err != nil {
				return err
			}
			return Run(cmd, func(ctx context.Context, c *google.Client) (any, *Meta, error) {
				if _, err := c.Raw(ctx, s.API, "DELETE", path, s.Query, nil); err != nil {
					return nil, nil, err
				}
				return Ack("deleted", path), nil, nil
			})
		},
	}
	cmd.Flags().Bool("yes", false, "확인 프롬프트를 건너뛴다")
	if s.Setup != nil {
		s.Setup(cmd)
	}
	return cmd
}

type ack struct {
	Action string `json:"action"`
	Target string `json:"target"`
}

// Ack는 값을 돌려주지 않는 동작의 결과(무엇을 했나·대상)다.
func Ack(action, target string) any {
	return View(ack{Action: action, Target: target}, "ACTION", action, "TARGET", target)
}

// Esc는 경로 한 마디로 쓸 값을 이스케이프한다(인자가 "/"·".."로 경로를 벗어나지 못하게).
func Esc(s string) string { return url.PathEscape(s) }
