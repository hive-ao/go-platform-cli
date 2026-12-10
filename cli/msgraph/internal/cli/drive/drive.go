// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package drive is the `drive` command: OneDrive files and folders. A
// reference is a path starting with "/" or an item ID. There is no delete;
// sharing and overwriting are guarded.
package drive

import (
	"bytes"
	"context"
	"io"
	"os"
	"path"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

var itemCols = []cliutil.Col{
	{Head: "ID", Path: "id", Width: 20}, {Head: "NAME", Path: "name", Width: 40}, {Head: "SIZE", Path: "size"},
	{Head: "MODIFIED", Path: "lastModifiedDateTime"}, {Head: "FOLDER", Path: "folder.childCount"},
}

// NewCommand returns the `drive` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "drive", Short: "OneDrive — 파일·폴더·공유 (삭제는 제공하지 않는다)"}
	cmd.AddCommand(newInfoCmd(), newLsCmd(), newViewCmd(), newSearchCmd(), newMkdirCmd(), newUploadCmd(),
		newDownloadCmd(), newMoveCmd(), newShareCmd(), newPermissionsCmd())
	return cmd
}

func newInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use: "info", Short: "드라이브 정보(용량)를 본다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.GetDrive(ctx)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "TYPE", Path: "driveType"},
					cliutil.Col{Head: "OWNER", Path: "owner.user.displayName"}, cliutil.Col{Head: "USED", Path: "quota.used"},
					cliutil.Col{Head: "TOTAL", Path: "quota.total"}), nil, nil
			})
		},
	}
}

func newLsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "ls [경로|ID]", Short: "폴더의 항목을 나열한다 (기본: 루트)", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref := "/"
			if len(args) == 1 {
				ref = args[0]
			}
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListChildren(ctx, ref, limit)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("items", items, itemCols), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().Int("limit", 100, "최대 개수")
	return cmd
}

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use: "view <경로|ID>", Short: "파일·폴더 정보를 본다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.GetItem(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "NAME", Path: "name"},
					cliutil.Col{Head: "SIZE", Path: "size"}, cliutil.Col{Head: "MODIFIED", Path: "lastModifiedDateTime"},
					cliutil.Col{Head: "PATH", Path: "parentReference.path"}, cliutil.Col{Head: "WEB", Path: "webUrl"}), nil, nil
			})
		},
	}
}

func newSearchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "search <검색어>", Short: "이름·내용으로 파일을 찾는다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.SearchDrive(ctx, args[0], limit)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("items", items, itemCols), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().Int("limit", 25, "최대 개수")
	return cmd
}

func newMkdirCmd() *cobra.Command {
	return &cobra.Command{
		Use: "mkdir <상위 경로|ID> <이름>", Short: "폴더를 만든다 (같은 이름이 있으면 실패한다)", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateFolder(ctx, args[0], args[1])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "NAME", Path: "name"}), nil, nil
			})
		},
	}
}

func newUploadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "upload <로컬 파일> <올릴 경로>", Short: "파일을 올린다 (4MiB 넘으면 나눠서; 같은 이름이 있으면 실패, --overwrite는 허용 목록 필요)", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			overwrite, _ := cmd.Flags().GetBool("overwrite")
			if overwrite {
				if err := cliutil.Guard(cmd, "같은 이름의 파일 내용을 덮어씁니다", "overwrite"); err != nil {
					return err
				}
			}
			data, err := os.ReadFile(args[0])
			if err != nil {
				return cliutil.Args("로컬 파일을 읽을 수 없습니다: %v", err)
			}
			dest := args[1]
			if len(dest) > 0 && dest[len(dest)-1] == '/' { // a folder: keep the file name
				dest += path.Base(args[0])
			}
			return cliutil.RunLong(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.Upload(ctx, dest, data, overwrite)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "NAME", Path: "name"},
					cliutil.Col{Head: "SIZE", Path: "size"}, cliutil.Col{Head: "WEB", Path: "webUrl"}), nil, nil
			})
		},
	}
	cmd.Flags().Bool("overwrite", false, "같은 이름의 파일을 덮어쓴다 (허용 목록 필요)")
	return cmd
}

func newDownloadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "download <경로|ID>", Short: "파일을 내려받는다 (-o가 없으면 표준 출력, 기존 로컬 파일은 --force 없이 덮지 않는다)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out, _ := cmd.Flags().GetString("output")
			force, _ := cmd.Flags().GetBool("force")
			if agentMode, _ := cmd.Flags().GetBool("agent"); agentMode && out == "" {
				return cliutil.Args("--agent에서는 -o <파일>이 필요합니다 (표준 출력은 JSON 결과 전용)")
			}
			return cliutil.RunLong(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				var buf bytes.Buffer
				n, err := c.Download(ctx, args[0], &buf)
				if err != nil {
					return nil, nil, err
				}
				if out == "" {
					_, err := io.Copy(cmd.OutOrStdout(), &buf)
					return nil, nil, err
				}
				flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
				if force {
					flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
				}
				f, err := os.OpenFile(out, flags, 0o600)
				if err != nil {
					return nil, nil, cliutil.Args("저장할 파일을 열 수 없습니다: %v", err)
				}
				defer f.Close()
				if _, err := f.Write(buf.Bytes()); err != nil {
					return nil, nil, err
				}
				return cliutil.Done("download", "output", out, "bytes", strconv.FormatInt(n, 10)), nil, nil
			})
		},
	}
	cmd.Flags().StringP("output", "o", "", "저장할 로컬 파일 (없으면 표준 출력)")
	cmd.Flags().Bool("force", false, "기존 로컬 파일을 덮어쓴다")
	return cmd
}

func newMoveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "move <경로|ID>", Short: "이름을 바꾸거나 다른 폴더로 옮긴다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("name")
			to, _ := cmd.Flags().GetString("to")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.UpdateItem(ctx, args[0], name, to)
				if err != nil {
					return nil, nil, &cliutil.ArgError{Err: err}
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "NAME", Path: "name"},
					cliutil.Col{Head: "PATH", Path: "parentReference.path"}), nil, nil
			})
		},
	}
	cmd.Flags().String("name", "", "새 이름")
	cmd.Flags().String("to", "", "옮길 폴더 (/경로 또는 ID)")
	return cmd
}

func newShareCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "share <경로|ID>", Short: "공유 링크를 만든다 (링크를 가진 사람이 열 수 있어 허용 목록 필요)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "공유 링크는 만든 뒤 회수할 수 없고 링크를 가진 사람이 파일을 엽니다"); err != nil {
				return err
			}
			typ, _ := cmd.Flags().GetString("type")
			scope, _ := cmd.Flags().GetString("scope")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateShareLink(ctx, args[0], typ, scope)
				if err != nil {
					return nil, nil, &cliutil.ArgError{Err: err}
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "TYPE", Path: "link.type"},
					cliutil.Col{Head: "SCOPE", Path: "link.scope"}, cliutil.Col{Head: "URL", Path: "link.webUrl"}), nil, nil
			})
		},
	}
	cmd.Flags().String("type", msgraph.LinkView, "view | edit")
	cmd.Flags().String("scope", msgraph.ScopeOrganization, "organization | anonymous")
	return cmd
}

func newPermissionsCmd() *cobra.Command {
	return &cobra.Command{
		Use: "permissions <경로|ID>", Short: "누구와 어떤 링크로 공유됐는지 본다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListPermissions(ctx, args[0], 100)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("permissions", items, []cliutil.Col{
					{Head: "ID", Path: "id", Width: 20}, {Head: "ROLES", Path: "roles"},
					{Head: "LINK", Path: "link.webUrl", Width: 50}, {Head: "GRANTED_TO", Path: "grantedToV2.user.displayName"}}), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
}
