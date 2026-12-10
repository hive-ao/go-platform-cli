// @author Seok Kyun. Choi.
// @since 2026-12-10
package bot

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
)

func newChatCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "chat", Short: "채팅 정보 — 정보·인원 수·관리자·구성원"}
	cmd.AddCommand(newChatInfoCmd(), newChatCountCmd(), newChatAdminsCmd(), newChatMemberCmd())
	return cmd
}

func newChatInfoCmd() *cobra.Command {
	var full bool
	cmd := &cobra.Command{
		Use:   "info <chat>",
		Short: "채팅 정보 (getChat)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			if full {
				raw, err := b.GetChatRaw(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, raw, nil)
			}
			c, err := b.GetChat(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, c, nil, cliutil.KV(
				"id", strconv.FormatInt(c.ID, 10), "type", c.Type, "title", c.Title, "username", c.Username,
				"first_name", c.First, "last_name", c.Last))
		},
	}
	cmd.Flags().BoolVar(&full, "full", false, "서버가 준 getChat 결과 전체(JSON)")
	return cmd
}

func newChatCountCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "members-count <chat>",
		Short: "채팅 인원 수 (getChatMemberCount)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			n, err := b.GetChatMemberCount(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, map[string]any{"chat": args[0], "count": n}, nil,
				cliutil.KV("chat", args[0], "count", strconv.Itoa(n)))
		},
	}
}

type chatMember struct {
	Status string `json:"status"`
	User   struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
		First    string `json:"first_name"`
		Last     string `json:"last_name"`
	} `json:"user"`
	Title string `json:"custom_title"`
}

type membersTable []chatMember

func (t membersTable) Header() []string {
	return []string{"USER_ID", "USERNAME", "NAME", "STATUS", "TITLE"}
}
func (t membersTable) Rows() [][]string {
	rows := make([][]string, 0, len(t))
	for _, m := range t {
		rows = append(rows, []string{strconv.FormatInt(m.User.ID, 10), m.User.Username, m.User.First + " " + m.User.Last, m.Status, m.Title})
	}
	return rows
}

func newChatAdminsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "admins <chat>",
		Short: "관리자 목록 (getChatAdministrators)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			raw, err := b.GetChatAdministrators(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			var ms membersTable
			if err := json.Unmarshal(raw, &ms); err != nil {
				return fmt.Errorf("관리자 목록을 해석할 수 없습니다: %w", err)
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, raw, &cliutil.Meta{Total: len(ms)}, ms)
		},
	}
}

func newChatMemberCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "member <chat> <user_id>",
		Short: "구성원 한 명의 상태·권한 (getChatMember)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			uid, err := strconv.ParseInt(args[1], 10, 64)
			if err != nil || uid <= 0 {
				return fmt.Errorf("user id는 양의 정수여야 합니다: %q", args[1])
			}
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			raw, err := b.GetChatMember(cmd.Context(), args[0], uid)
			if err != nil {
				return err
			}
			var m chatMember
			if err := json.Unmarshal(raw, &m); err != nil {
				return fmt.Errorf("구성원 정보를 해석할 수 없습니다: %w", err)
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, raw, nil, membersTable{m})
		},
	}
}

func newFileCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "file", Short: "파일 — 정보·내려받기"}
	cmd.AddCommand(newFileInfoCmd(), newFileDownloadCmd())
	return cmd
}

func newFileInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info <file_id>",
		Short: "파일의 내려받기 경로·크기 (getFile)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			fi, err := b.GetFile(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, fi, nil, cliutil.KV(
				"file_id", fi.FileID, "file_path", fi.FilePath, "size", strconv.FormatInt(fi.FileSize, 10)))
		},
	}
}

func newFileDownloadCmd() *cobra.Command {
	var out string
	cmd := &cobra.Command{
		Use:   "download <file_id>",
		Short: "파일을 내려받는다 (getFile + 파일 서버)",
		Long:  "봇 API는 20MB까지 내려받게 한다. -o를 생략하면 표준 출력으로 쓴다(에이전트 모드는 -o가 필요하다).",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			if out == "" && cfg.Agent.Enabled {
				return fmt.Errorf("에이전트 모드에서는 -o <경로>가 필요합니다")
			}
			fi, err := b.GetFile(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if fi.FilePath == "" {
				return fmt.Errorf("내려받을 수 없는 파일입니다 (file_path 없음 — 20MB 초과)")
			}
			if out == "" {
				_, err := b.Download(cmd.Context(), fi.FilePath, cmd.OutOrStdout())
				return err
			}
			f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
			if err != nil {
				return fmt.Errorf("출력 파일을 만들 수 없습니다(이미 있으면 덮어쓰지 않습니다): %w", err)
			}
			n, derr := b.Download(cmd.Context(), fi.FilePath, f)
			if cerr := f.Close(); derr == nil {
				derr = cerr
			}
			if derr != nil {
				_ = os.Remove(out)
				return derr
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, map[string]any{"file_id": fi.FileID, "path": out, "bytes": n}, nil,
				cliutil.KV("path", out, "bytes", strconv.FormatInt(n, 10)))
		},
	}
	cmd.Flags().StringVarP(&out, "out", "o", "", "저장할 파일 경로 (이미 있으면 거절)")
	return cmd
}
