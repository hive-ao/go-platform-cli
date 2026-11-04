// @author Seok Kyun. Choi.
// @since 2026-10-09
package video

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
)

// NewCommand returns the `video` command with list, view, upload, update and thumbnail.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "video",
		Short: "영상을 조회·업로드·수정한다 (삭제는 제공하지 않는다)",
	}
	cmd.AddCommand(newListCmd(), newViewCmd(), newUploadCmd(), newUpdateCmd(), newThumbnailCmd())
	return cmd
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "영상을 최신순으로 나열한다 (기본: 내 업로드). 설명은 200자로 잘린다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			playlist, _ := cmd.Flags().GetString("playlist")
			mine, _ := cmd.Flags().GetBool("mine")
			if mine && playlist != "" {
				return cliutil.Args("--mine과 --playlist는 함께 쓸 수 없습니다")
			}
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				vs, err := c.ListVideos(ctx, youtube.VideosOptions{PlaylistID: playlist, Limit: limit})
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, 0, len(vs))
				for _, v := range vs {
					rows = append(rows, []string{v.ID, cliutil.Cell(v.Title, 50), v.Privacy, v.PublishedAt, fmt.Sprint(v.ViewCount), fmt.Sprint(v.LikeCount), fmt.Sprint(v.CommentCount)})
				}
				return cliutil.List("videos", vs, []string{"ID", "TITLE", "PRIVACY", "PUBLISHED", "VIEWS", "LIKES", "COMMENTS"}, rows), &cliutil.Meta{Total: len(vs)}, nil
			})
		},
	}
	cmd.Flags().Bool("mine", false, "내 업로드 (기본 동작)")
	cmd.Flags().String("playlist", "", "이 재생목록의 영상")
	cmd.Flags().Int("limit", 25, "최대 영상 수 (기본 25, 최대 200)")
	return cmd
}

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <videoId>",
		Short: "영상 하나의 제목·전체 설명·태그·공개 상태·통계를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				v, err := c.GetVideo(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(v,
					"ID", v.ID, "TITLE", v.Title, "PRIVACY", v.Privacy, "PUBLISH_AT", v.PublishAt, "PUBLISHED", v.PublishedAt,
					"CHANNEL", v.ChannelTitle+" ("+v.ChannelID+")", "DURATION", v.Duration, "CATEGORY", v.CategoryID,
					"TAGS", fmt.Sprint(v.Tags), "VIEWS", fmt.Sprint(v.ViewCount), "LIKES", fmt.Sprint(v.LikeCount),
					"COMMENTS", fmt.Sprint(v.CommentCount), "DESCRIPTION", v.Description), nil, nil
			})
		},
	}
}

func newUploadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "upload <파일>",
		Short: "영상을 업로드한다 (재개 가능, 기본 공개 상태 private, 쿼터 약 1,600단위)",
		Long: `영상 파일을 재개 가능한(resumable) 업로드로 올린다. 진행률은 표준 오류로만 나가고 표준 출력에는 결과 하나만 나온다.

기본 공개 상태는 private이다. 공개(public)는 --privacy public으로 명시해야 한다.
--publish-at을 주면 private으로 예약되며 그 시각에 공개된다(public/unlisted와 함께 쓸 수 없다).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			title, _ := cmd.Flags().GetString("title")
			desc, _ := cmd.Flags().GetString("description")
			tags, _ := cmd.Flags().GetString("tags")
			privacy, _ := cmd.Flags().GetString("privacy")
			category, _ := cmd.Flags().GetString("category")
			publishAt, _ := cmd.Flags().GetString("publish-at")

			if title == "" {
				return cliutil.Args("--title이 필요합니다")
			}
			if err := cliutil.CheckPrivacy(privacy); err != nil {
				return err
			}
			in := youtube.UploadInput{Title: title, Description: desc, Tags: cliutil.Split(tags), Privacy: privacy, CategoryID: category}
			if publishAt != "" {
				if privacy != youtube.PrivacyPrivate {
					return cliutil.Args("--publish-at은 --privacy private(기본값)과만 쓸 수 있습니다")
				}
				t, err := cliutil.ParseTime("publish-at", publishAt)
				if err != nil {
					return err
				}
				in.PublishAt = t
			}
			f, err := openFile(args[0])
			if err != nil {
				return err
			}
			defer f.Close()
			in.Media = f
			in.Progress = progress(cmd.ErrOrStderr())

			return cliutil.RunLong(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				v, err := c.UploadVideo(ctx, in)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(v, "ID", v.ID, "TITLE", v.Title, "PRIVACY", v.Privacy, "PUBLISH_AT", v.PublishAt,
					"URL", "https://youtu.be/"+v.ID), nil, nil
			})
		},
	}
	cmd.Flags().String("title", "", "제목 (필수)")
	cmd.Flags().String("description", "", "설명")
	cmd.Flags().String("tags", "", "태그, 쉼표 구분")
	cmd.Flags().String("privacy", youtube.PrivacyPrivate, "private | unlisted | public (public은 명시했을 때만)")
	cmd.Flags().String("category", "", "카테고리 ID (기본 22)")
	cmd.Flags().String("publish-at", "", "예약 공개 시각 RFC 3339 (private으로 올라간다)")
	return cmd
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <videoId>",
		Short: "영상의 제목·설명·태그·공개 상태·예약 시각을 바꾼다 (준 필드만, 쿼터 약 51단위)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			var in youtube.UpdateInput
			if fl.Changed("title") {
				v, _ := fl.GetString("title")
				in.Title = &v
			}
			if fl.Changed("description") {
				v, _ := fl.GetString("description")
				in.Description = &v
			}
			if fl.Changed("tags") {
				v, _ := fl.GetString("tags")
				tags := cliutil.Split(v)
				if tags == nil {
					tags = []string{}
				}
				in.Tags = &tags
			}
			if fl.Changed("privacy") {
				v, _ := fl.GetString("privacy")
				if err := cliutil.CheckPrivacy(v); err != nil {
					return err
				}
				in.Privacy = &v
			}
			if fl.Changed("publish-at") {
				v, _ := fl.GetString("publish-at")
				t, err := cliutil.ParseTime("publish-at", v)
				if err != nil {
					return err
				}
				in.PublishAt = &t
			}
			if in.Title == nil && in.Description == nil && in.Tags == nil && in.Privacy == nil && in.PublishAt == nil {
				return cliutil.Args("바꿀 항목이 없습니다 — --title, --description, --tags, --privacy, --publish-at 중 하나 이상")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				v, err := c.UpdateVideo(ctx, args[0], in)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(v, "ID", v.ID, "TITLE", v.Title, "PRIVACY", v.Privacy, "PUBLISH_AT", v.PublishAt, "TAGS", fmt.Sprint(v.Tags)), nil, nil
			})
		},
	}
	cmd.Flags().String("title", "", "새 제목")
	cmd.Flags().String("description", "", "새 설명 (빈 값이면 비운다)")
	cmd.Flags().String("tags", "", "새 태그, 쉼표 구분 (빈 값이면 비운다)")
	cmd.Flags().String("privacy", "", "private | unlisted | public")
	cmd.Flags().String("publish-at", "", "예약 공개 시각 RFC 3339 (private으로 바뀐다)")
	return cmd
}

func newThumbnailCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "thumbnail <videoId> <이미지파일>",
		Short: "영상 썸네일을 설정한다 (쿼터 약 50단위)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := openFile(args[1])
			if err != nil {
				return err
			}
			defer f.Close()
			return cliutil.RunLong(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				if err := c.SetThumbnail(ctx, args[0], f); err != nil {
					return nil, nil, err
				}
				res := struct {
					VideoID string `json:"videoId"`
					Updated bool   `json:"updated"`
				}{args[0], true}
				return cliutil.View(res, "VIDEO", args[0], "THUMBNAIL", filepath.Base(args[1])), nil, nil
			})
		},
	}
}

// openFile opens a user-supplied media file, reporting a missing file or a
// directory as invalid input before any API call is made.
func openFile(path string) (*os.File, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, cliutil.Args("파일을 열 수 없습니다: %v", err)
	}
	if st.IsDir() {
		return nil, cliutil.Args("파일이 아니라 디렉터리입니다: %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, cliutil.Args("파일을 열 수 없습니다: %v", err)
	}
	return f, nil
}

// progress reports upload progress to w (standard error), never to the
// result stream.
func progress(w io.Writer) func(sent, total int64) {
	return func(sent, total int64) {
		if total > 0 {
			fmt.Fprintf(w, "업로드 %d/%d bytes (%d%%)\n", sent, total, sent*100/total)
			return
		}
		fmt.Fprintf(w, "업로드 %d bytes\n", sent)
	}
}
