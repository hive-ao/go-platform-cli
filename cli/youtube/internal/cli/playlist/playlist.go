// @author Seok Kyun. Choi.
// @since 2026-10-09
package playlist

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
)

// NewCommand returns the `playlist` command (삭제·항목 제거는 제공하지 않는다).
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "playlist",
		Short: "재생목록을 조회·생성·수정한다 (삭제는 제공하지 않는다)",
	}
	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd(), newAddCmd())
	return cmd
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "재생목록을 나열한다 (기본: 내 재생목록)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			channelID, _ := cmd.Flags().GetString("channel")
			mine, _ := cmd.Flags().GetBool("mine")
			if mine && channelID != "" {
				return cliutil.Args("--mine과 --channel은 함께 쓸 수 없습니다")
			}
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				ps, err := c.ListPlaylists(ctx, youtube.PlaylistsOptions{ChannelID: channelID, Limit: limit})
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, 0, len(ps))
				for _, p := range ps {
					rows = append(rows, []string{p.ID, cliutil.Cell(p.Title, 50), p.Privacy, fmt.Sprint(p.ItemCount), p.PublishedAt})
				}
				return cliutil.List("playlists", ps, []string{"ID", "TITLE", "PRIVACY", "ITEMS", "PUBLISHED"}, rows), &cliutil.Meta{Total: len(ps)}, nil
			})
		},
	}
	cmd.Flags().Bool("mine", false, "내 재생목록 (기본 동작)")
	cmd.Flags().String("channel", "", "이 채널의 재생목록")
	cmd.Flags().Int("limit", 25, "최대 개수 (기본 25, 최대 200)")
	return cmd
}

func newViewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "view <playlistId>",
		Short: "재생목록과 그 항목을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				p, err := c.GetPlaylist(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				items, err := c.ListPlaylistItems(ctx, args[0], limit)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, 0, len(items))
				for _, it := range items {
					rows = append(rows, []string{fmt.Sprint(it.Position), it.VideoID, cliutil.Cell(it.Title, 60), it.ID})
				}
				obj := struct {
					Playlist *youtube.Playlist      `json:"playlist"`
					Items    []youtube.PlaylistItem `json:"items"`
				}{p, items}
				head := fmt.Sprintf("%s (%s) %s — %d개", p.Title, p.ID, p.Privacy, p.ItemCount)
				return cliutil.Table(obj, []string{"POS", "VIDEO", "TITLE", "ITEM_ID"}, append([][]string{{"", "", head, ""}}, rows...)), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().Int("limit", 25, "최대 항목 수 (기본 25, 최대 200)")
	return cmd
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "재생목록을 만든다 (기본 공개 상태 private, 쿼터 50단위)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			title, _ := cmd.Flags().GetString("title")
			desc, _ := cmd.Flags().GetString("description")
			privacy, _ := cmd.Flags().GetString("privacy")
			if title == "" {
				return cliutil.Args("--title이 필요합니다")
			}
			if err := cliutil.CheckPrivacy(privacy); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				p, err := c.CreatePlaylist(ctx, youtube.CreatePlaylistInput{Title: title, Description: desc, Privacy: privacy})
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(p, "ID", p.ID, "TITLE", p.Title, "PRIVACY", p.Privacy), nil, nil
			})
		},
	}
	cmd.Flags().String("title", "", "제목 (필수)")
	cmd.Flags().String("description", "", "설명")
	cmd.Flags().String("privacy", youtube.PrivacyPrivate, "private | unlisted | public (public은 명시했을 때만)")
	return cmd
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <playlistId>",
		Short: "재생목록의 제목·설명·공개 상태를 바꾼다 (준 필드만)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			var in youtube.UpdatePlaylistInput
			if fl.Changed("title") {
				v, _ := fl.GetString("title")
				in.Title = &v
			}
			if fl.Changed("description") {
				v, _ := fl.GetString("description")
				in.Description = &v
			}
			if fl.Changed("privacy") {
				v, _ := fl.GetString("privacy")
				if err := cliutil.CheckPrivacy(v); err != nil {
					return err
				}
				in.Privacy = &v
			}
			if in.Title == nil && in.Description == nil && in.Privacy == nil {
				return cliutil.Args("바꿀 항목이 없습니다 — --title, --description, --privacy 중 하나 이상")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				p, err := c.UpdatePlaylist(ctx, args[0], in)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(p, "ID", p.ID, "TITLE", p.Title, "PRIVACY", p.Privacy), nil, nil
			})
		},
	}
	cmd.Flags().String("title", "", "새 제목")
	cmd.Flags().String("description", "", "새 설명 (빈 값이면 비운다)")
	cmd.Flags().String("privacy", "", "private | unlisted | public")
	return cmd
}

func newAddCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add <playlistId> <videoId>",
		Short: "재생목록 끝에 영상을 추가한다 (쿼터 50단위)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				it, err := c.AddPlaylistItem(ctx, args[0], args[1])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(it, "ITEM_ID", it.ID, "VIDEO", it.VideoID, "TITLE", it.Title, "POSITION", fmt.Sprint(it.Position)), nil, nil
			})
		},
	}
}
