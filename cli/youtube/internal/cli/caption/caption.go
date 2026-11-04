// @author Seok Kyun. Choi.
// @since 2026-10-09
package caption

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
)

// NewCommand returns the `caption` command with list and upload (삭제는 제공하지 않는다).
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "caption",
		Short: "자막 트랙을 조회·업로드한다 (삭제는 제공하지 않는다)",
	}
	cmd.AddCommand(newListCmd(), newUploadCmd())
	return cmd
}

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <videoId>",
		Short: "영상의 자막 트랙을 나열한다 (쿼터 50단위)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				cs, err := c.ListCaptions(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, 0, len(cs))
				for _, cp := range cs {
					rows = append(rows, []string{cp.ID, cp.Language, cliutil.Cell(cp.Name, 30), cp.TrackKind, cp.Status, fmt.Sprint(cp.IsDraft), cp.LastUpdated})
				}
				return cliutil.List("captions", cs, []string{"ID", "LANG", "NAME", "KIND", "STATUS", "DRAFT", "UPDATED"}, rows), &cliutil.Meta{Total: len(cs)}, nil
			})
		},
	}
}

func newUploadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "upload <videoId> <자막파일>",
		Short: "자막 트랙을 올린다 (SRT·SBV·VTT 등, 쿼터 400단위)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			lang, _ := cmd.Flags().GetString("language")
			name, _ := cmd.Flags().GetString("name")
			draft, _ := cmd.Flags().GetBool("draft")
			if strings.TrimSpace(lang) == "" {
				return cliutil.Args("--language가 필요합니다 (BCP-47, 예: ko)")
			}
			st, err := os.Stat(args[1])
			if err != nil || st.IsDir() {
				return cliutil.Args("자막 파일을 열 수 없습니다: %s", args[1])
			}
			f, err := os.Open(args[1])
			if err != nil {
				return cliutil.Args("자막 파일을 열 수 없습니다: %v", err)
			}
			defer f.Close()
			return cliutil.RunLong(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				cp, err := c.UploadCaption(ctx, youtube.UploadCaptionInput{VideoID: args[0], Language: lang, Name: name, Media: f, IsDraft: draft})
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(cp, "ID", cp.ID, "LANG", cp.Language, "NAME", cp.Name, "STATUS", cp.Status, "DRAFT", fmt.Sprint(cp.IsDraft)), nil, nil
			})
		},
	}
	cmd.Flags().String("language", "", "언어 코드 BCP-47 (필수, 예: ko)")
	cmd.Flags().String("name", "", "트랙 이름")
	cmd.Flags().Bool("draft", false, "비공개 초안으로 올린다")
	return cmd
}
