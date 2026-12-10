// @author Seok Kyun. Choi.
// @since 2026-12-10
package drive

import (
	"context"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `drive` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "drive", Short: "드라이브 — 파일·폴더·공유·내려받기·올리기"}
	cmd.AddCommand(newAboutCmd(), newListCmd(), newViewCmd(), newMkdirCmd(), newUploadCmd(), newUpdateContentCmd(), newUpdateCmd(),
		newMoveCmd(), newCopyCmd(), newTrashCmd(true), newTrashCmd(false), newDownloadCmd(), newExportCmd(), newDrivesCmd(),
		newPermissionCmd(),
		cliutil.NewDelete(cliutil.DeleteSpec{
			Use: "delete <fileId>", Short: "파일을 휴지통을 거치지 않고 영구 삭제한다", Reason: "파일이 영구히 사라진다(휴지통에도 남지 않는다)", Prompt: "%s 파일을 영구 삭제하시겠습니까?",
			API: google.Drive, Args: cobra.ExactArgs(1), Query: map[string][]string{"supportsAllDrives": {"true"}},
			Path: func(a []string) (string, error) { return "files/" + cliutil.Esc(a[0]), nil },
		}),
		newEmptyTrashCmd())
	return cmd
}

func fileRow(f google.File) []string {
	kind := f.MimeType
	if f.MimeType == google.MimeFolder {
		kind = "folder"
	}
	return []string{f.ID, cliutil.Cell(f.Name, 50), kind, f.Size, f.ModifiedTime}
}

var fileHead = []string{"ID", "NAME", "TYPE", "SIZE", "MODIFIED"}

func fileView(f *google.File) any {
	owners := make([]string, len(f.Owners))
	for i, o := range f.Owners {
		owners[i] = o.EmailAddress
	}
	return cliutil.View(f, "ID", f.ID, "NAME", f.Name, "TYPE", f.MimeType, "SIZE", f.Size, "PARENTS", strings.Join(f.Parents, ","),
		"OWNERS", strings.Join(owners, ","), "SHARED", fmt.Sprint(f.Shared), "TRASHED", fmt.Sprint(f.Trashed), "MODIFIED", f.ModifiedTime, "LINK", f.WebViewLink)
}

func newAboutCmd() *cobra.Command {
	return &cobra.Command{
		Use: "about", Short: "내 계정과 저장 공간", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				a, err := c.About(ctx)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(a, "USER", a.User.EmailAddress, "NAME", a.User.DisplayName, "LIMIT", a.StorageQuota.Limit,
					"USAGE", a.StorageQuota.Usage, "IN_DRIVE", a.StorageQuota.UsageInDrive, "TRASH", a.StorageQuota.UsageInDriveTrash), nil, nil
			})
		},
	}
}

func quote(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `'`, `\'`) }

func newListCmd() *cobra.Command {
	var o google.FileListOpts
	var name, parent, extra string
	var withTrashed, shared bool
	cmd := &cobra.Command{
		Use: "list", Short: "파일 목록 (기본: 휴지통 제외)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var parts []string
			if !withTrashed {
				parts = append(parts, "trashed = false")
			}
			if name != "" {
				parts = append(parts, fmt.Sprintf("name contains '%s'", quote(name)))
			}
			if parent != "" {
				parts = append(parts, fmt.Sprintf("'%s' in parents", quote(parent)))
			}
			if extra != "" {
				parts = append(parts, "("+extra+")")
			}
			o.Q = strings.Join(parts, " and ")
			o.AllDrives = shared
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListFiles(ctx, o)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Files))
				for i, f := range l.Files {
					rows[i] = fileRow(f)
				}
				return cliutil.ListPage("files", l.Files, l.NextPageToken, fileHead, rows), &cliutil.Meta{Total: len(l.Files), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "이름에 이 글이 들어간 파일")
	cmd.Flags().StringVar(&parent, "parent", "", "이 폴더 ID 안의 파일 (루트는 root)")
	cmd.Flags().StringVarP(&extra, "query", "q", "", `드라이브 검색식을 더한다 (예: "mimeType = 'application/pdf'")`)
	cmd.Flags().BoolVar(&withTrashed, "trashed", false, "휴지통의 파일도 포함")
	cmd.Flags().BoolVar(&shared, "all-drives", false, "공유 드라이브도 포함")
	cmd.Flags().StringVar(&o.DriveID, "drive-id", "", "이 공유 드라이브만")
	cmd.Flags().StringVar(&o.OrderBy, "order-by", "", `정렬 (예: "modifiedTime desc", "name")`)
	cmd.Flags().IntVar(&o.PageSize, "max", 25, "가져올 최대 개수")
	cmd.Flags().StringVar(&o.PageToken, "page-token", "", "다음 쪽 토큰")
	return cmd
}

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use: "view <fileId>", Short: "파일 메타데이터", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				f, err := c.GetFile(ctx, args[0], "")
				if err != nil {
					return nil, nil, err
				}
				return fileView(f), nil, nil
			})
		},
	}
}

func newMkdirCmd() *cobra.Command {
	var parent string
	cmd := &cobra.Command{
		Use: "mkdir <이름>", Short: "폴더를 만든다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				f, err := c.CreateFolder(ctx, args[0], parent)
				if err != nil {
					return nil, nil, err
				}
				return fileView(f), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&parent, "parent", "", "상위 폴더 ID (기본 내 드라이브 루트)")
	return cmd
}

func mimeOf(path, override string) string {
	if override != "" {
		return override
	}
	return mime.TypeByExtension(filepath.Ext(path))
}

func newUploadCmd() *cobra.Command {
	var name, parent, mimeType string
	cmd := &cobra.Command{
		Use: "upload <파일>", Short: "파일을 올린다 (내용을 메모리에 올려 보내므로 아주 큰 파일에는 맞지 않는다)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fh, err := os.Open(args[0])
			if err != nil {
				return cliutil.Args("올릴 파일을 열 수 없습니다: %v", err)
			}
			defer fh.Close()
			n := name
			if n == "" {
				n = filepath.Base(args[0])
			}
			var parents []string
			if parent != "" {
				parents = []string{parent}
			}
			return cliutil.RunLong(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				f, err := c.UploadFile(ctx, n, mimeOf(args[0], mimeType), parents, fh)
				if err != nil {
					return nil, nil, err
				}
				return fileView(f), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "드라이브에 둘 이름 (기본 파일 이름)")
	cmd.Flags().StringVar(&parent, "parent", "", "넣을 폴더 ID (기본 루트)")
	cmd.Flags().StringVar(&mimeType, "mime", "", "MIME 형식 (기본 확장자로 추정)")
	return cmd
}

func newUpdateContentCmd() *cobra.Command {
	var mimeType string
	cmd := &cobra.Command{
		Use: "update-content <fileId> <파일>", Short: "기존 파일의 내용을 새 파일로 바꾼다", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			fh, err := os.Open(args[1])
			if err != nil {
				return cliutil.Args("파일을 열 수 없습니다: %v", err)
			}
			defer fh.Close()
			return cliutil.RunLong(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				f, err := c.UpdateFileContent(ctx, args[0], mimeOf(args[1], mimeType), fh)
				if err != nil {
					return nil, nil, err
				}
				return fileView(f), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&mimeType, "mime", "", "MIME 형식 (기본 확장자로 추정)")
	return cmd
}

func newUpdateCmd() *cobra.Command {
	var name, desc string
	var star, unstar bool
	cmd := &cobra.Command{
		Use: "update <fileId>", Short: "이름·설명·별표를 고친다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if star && unstar {
				return cliutil.Args("--star와 --unstar는 함께 쓸 수 없습니다")
			}
			u := google.FileUpdate{Name: name, Description: desc}
			if star || unstar {
				v := star
				u.Starred = &v
			}
			if u.Name == "" && u.Description == "" && u.Starred == nil {
				return cliutil.Args("--name, --description, --star, --unstar 중 하나는 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				f, err := c.UpdateFile(ctx, args[0], u, nil, nil)
				if err != nil {
					return nil, nil, err
				}
				return fileView(f), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "새 이름")
	cmd.Flags().StringVar(&desc, "description", "", "새 설명")
	cmd.Flags().BoolVar(&star, "star", false, "별표를 단다")
	cmd.Flags().BoolVar(&unstar, "unstar", false, "별표를 뗀다")
	return cmd
}

func newMoveCmd() *cobra.Command {
	var to string
	cmd := &cobra.Command{
		Use: "move <fileId> --to <폴더ID>", Short: "파일을 다른 폴더로 옮긴다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if to == "" {
				return cliutil.Args("--to가 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				cur, err := c.GetFile(ctx, args[0], "id,parents")
				if err != nil {
					return nil, nil, err
				}
				f, err := c.UpdateFile(ctx, args[0], google.FileUpdate{}, []string{to}, cur.Parents)
				if err != nil {
					return nil, nil, err
				}
				return fileView(f), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "옮길 폴더 ID")
	return cmd
}

func newCopyCmd() *cobra.Command {
	var name, parent string
	cmd := &cobra.Command{
		Use: "copy <fileId>", Short: "파일을 복사한다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				f, err := c.CopyFile(ctx, args[0], name, parent)
				if err != nil {
					return nil, nil, err
				}
				return fileView(f), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "복사본 이름")
	cmd.Flags().StringVar(&parent, "parent", "", "복사본을 둘 폴더 ID")
	return cmd
}

func newTrashCmd(trash bool) *cobra.Command {
	use, short := "untrash <fileId>", "휴지통의 파일을 되살린다"
	if trash {
		use, short = "trash <fileId>", "파일을 휴지통으로 옮긴다 (되살릴 수 있다)"
	}
	return &cobra.Command{
		Use: use, Short: short, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				var f *google.File
				var err error
				if trash {
					f, err = c.TrashFile(ctx, args[0])
				} else {
					f, err = c.UntrashFile(ctx, args[0])
				}
				if err != nil {
					return nil, nil, err
				}
				return fileView(f), nil, nil
			})
		},
	}
}

func newEmptyTrashCmd() *cobra.Command {
	return cliutil.NewDelete(cliutil.DeleteSpec{
		Use: "empty-trash", Short: "휴지통을 비운다", Reason: "휴지통의 모든 파일이 영구히 사라진다", Prompt: "내 휴지통(%s)을 비우시겠습니까?",
		API: google.Drive, Args: cobra.NoArgs,
		Path: func([]string) (string, error) { return "files/trash", nil },
	})
}

// saveStream은 내려받은 내용을 파일(또는 표준 출력)로 흘린다.
func saveStream(cmd *cobra.Command, rc io.ReadCloser, out string) (any, *cliutil.Meta, error) {
	defer rc.Close()
	if out == "-" {
		if agent, _ := cmd.Flags().GetBool("agent"); agent {
			return nil, nil, cliutil.Args("--agent에서는 --output -를 쓸 수 없습니다 (JSON 봉투와 섞인다)")
		}
		_, err := io.Copy(cmd.OutOrStdout(), rc)
		return nil, nil, err
	}
	f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, nil, fmt.Errorf("파일을 열 수 없습니다 (%s): %w", out, err)
	}
	defer f.Close()
	n, err := io.Copy(f, rc)
	if err != nil {
		return nil, nil, err
	}
	return cliutil.Ack("saved", fmt.Sprintf("%s (%d bytes)", out, n)), nil, nil
}

func newDownloadCmd() *cobra.Command {
	var out string
	cmd := &cobra.Command{
		Use: "download <fileId> --output <파일>", Short: "파일을 내려받는다 (구글 문서·시트는 export)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if out == "" {
				return cliutil.Args("--output이 필요합니다 (-면 표준 출력)")
			}
			return cliutil.RunLong(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				rc, err := c.Download(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return saveStream(cmd, rc, out)
			})
		},
	}
	cmd.Flags().StringVarP(&out, "output", "o", "", "저장할 파일 (-면 표준 출력)")
	return cmd
}

func newExportCmd() *cobra.Command {
	var out, mimeType string
	cmd := &cobra.Command{
		Use: "export <fileId> --mime <형식> --output <파일>", Short: "구글 문서·시트·슬라이드를 PDF 등으로 내려받는다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if out == "" || mimeType == "" {
				return cliutil.Args("--mime(예: application/pdf)과 --output이 필요합니다")
			}
			return cliutil.RunLong(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				rc, err := c.Export(ctx, args[0], mimeType)
				if err != nil {
					return nil, nil, err
				}
				return saveStream(cmd, rc, out)
			})
		},
	}
	cmd.Flags().StringVarP(&out, "output", "o", "", "저장할 파일 (-면 표준 출력)")
	cmd.Flags().StringVar(&mimeType, "mime", "", "내보낼 MIME 형식 (예: application/pdf, text/csv)")
	return cmd
}

func newDrivesCmd() *cobra.Command {
	return &cobra.Command{
		Use: "drives", Short: "내가 볼 수 있는 공유 드라이브", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				ds, err := c.ListSharedDrives(ctx)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(ds))
				for i, d := range ds {
					rows[i] = []string{d.ID, d.Name}
				}
				return cliutil.List("drives", ds, []string{"ID", "NAME"}, rows), &cliutil.Meta{Total: len(ds)}, nil
			})
		},
	}
}

// ---- 공유 ----

func newPermissionCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "permission", Aliases: []string{"perm"}, Short: "파일 공유를 다룬다"}
	cmd.AddCommand(newPermList(), newPermShare(), newPermUpdate(),
		cliutil.NewDelete(cliutil.DeleteSpec{
			Use: "delete <fileId> <permissionId>", Short: "공유를 끊는다", Reason: "공유가 사라져 그 사람은 파일에 접근할 수 없게 된다", Prompt: "%s 공유를 끊으시겠습니까?",
			API: google.Drive, Args: cobra.ExactArgs(2), Query: map[string][]string{"supportsAllDrives": {"true"}},
			Path: func(a []string) (string, error) {
				return "files/" + cliutil.Esc(a[0]) + "/permissions/" + cliutil.Esc(a[1]), nil
			},
		}))
	return cmd
}

func permRow(p google.Permission) []string {
	who := p.EmailAddress
	if who == "" {
		who = p.Domain
	}
	return []string{p.ID, p.Type, p.Role, who, p.DisplayName}
}

var permHead = []string{"ID", "TYPE", "ROLE", "WHO", "NAME"}

func newPermList() *cobra.Command {
	return &cobra.Command{
		Use: "list <fileId>", Short: "파일의 공유 목록", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				ps, err := c.ListPermissions(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(ps))
				for i, p := range ps {
					rows[i] = permRow(p)
				}
				return cliutil.List("permissions", ps, permHead, rows), &cliutil.Meta{Total: len(ps)}, nil
			})
		},
	}
}

func newPermShare() *cobra.Command {
	var typ, role, email, domain, message string
	var notify bool
	cmd := &cobra.Command{
		Use: "share <fileId>", Short: "파일을 공유한다 (user·group은 --email, domain은 --domain, 링크가 있는 모두는 --type anyone)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if notify || message != "" {
				if err := cliutil.Guard(cmd, "공유 알림 메일이 나가고 취소할 수 없다", "notify"); err != nil {
					return err
				}
			}
			switch typ {
			case "user", "group":
				if email == "" {
					return cliutil.Args("--type %s에는 --email이 필요합니다", typ)
				}
			case "domain":
				if domain == "" {
					return cliutil.Args("--type domain에는 --domain이 필요합니다")
				}
				if err := cliutil.Guard(cmd, "도메인 전체에 공유하면 되돌려도 이미 본 사람이 있을 수 있다", "public"); err != nil {
					return err
				}
			case "anyone":
				if err := cliutil.Guard(cmd, "링크가 있는 누구나 볼 수 있게 된다(되돌려도 이미 본 사람이 있을 수 있다)", "public"); err != nil {
					return err
				}
			default:
				return cliutil.Args("--type은 user, group, domain, anyone 중 하나여야 합니다: %q", typ)
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				p, err := c.CreatePermission(ctx, args[0], google.Permission{Type: typ, Role: role, EmailAddress: email, Domain: domain},
					google.ShareOpts{Notify: notify, Message: message})
				if err != nil {
					return nil, nil, err
				}
				r := permRow(*p)
				return cliutil.View(p, "ID", r[0], "TYPE", r[1], "ROLE", r[2], "WHO", r[3]), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&typ, "type", "user", "user | group | domain | anyone (domain·anyone은 허용 목록이 필요하다)")
	cmd.Flags().StringVar(&role, "role", "reader", "reader | commenter | writer | fileOrganizer | organizer")
	cmd.Flags().StringVar(&email, "email", "", "사용자·그룹 이메일")
	cmd.Flags().StringVar(&domain, "domain", "", "도메인")
	cmd.Flags().BoolVar(&notify, "notify", false, "공유 받는 사람에게 알림 메일을 보낸다")
	cmd.Flags().StringVar(&message, "message", "", "알림 메일에 붙일 글 (--notify와 함께)")
	return cmd
}

func newPermUpdate() *cobra.Command {
	var role string
	cmd := &cobra.Command{
		Use: "update <fileId> <permissionId> --role <역할>", Short: "공유의 역할을 바꾼다", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if role == "" {
				return cliutil.Args("--role이 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				p, err := c.UpdatePermission(ctx, args[0], args[1], role)
				if err != nil {
					return nil, nil, err
				}
				r := permRow(*p)
				return cliutil.View(p, "ID", r[0], "TYPE", r[1], "ROLE", r[2], "WHO", r[3]), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&role, "role", "", "reader | commenter | writer | fileOrganizer | organizer")
	return cmd
}
