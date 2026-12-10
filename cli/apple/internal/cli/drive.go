// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/apple/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/apple/internal/osa"
)

// EnvDriveDir overrides the iCloud Drive folder (tests, or a relocated
// library).
const EnvDriveDir = "APPLE_CLI_DRIVE_DIR"

// driveRoot returns the iCloud Drive folder.
func driveRoot() (string, error) {
	if d := os.Getenv(EnvDriveDir); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", cliutil.Usagef("홈 폴더를 찾을 수 없습니다: %v", err)
	}
	return filepath.Join(home, "Library", "Mobile Documents", "com~apple~CloudDocs"), nil
}

// drivePath resolves rel inside the iCloud Drive folder. A path that leaves
// the folder (.. or a symlink pointing out) is a usage error.
func drivePath(cmd *cobra.Command, op, rel string) (root, abs string, err error) {
	if newRunner().Goos != "darwin" && os.Getenv(EnvDriveDir) == "" {
		return "", "", &osa.Error{Kind: osa.KindMacOnly, Op: op}
	}
	root, err = driveRoot()
	if err != nil {
		return "", "", err
	}
	if _, err := os.Stat(root); err != nil {
		return "", "", cliutil.Usagef("iCloud 드라이브 폴더를 열 수 없습니다(%s): %v — 시스템 설정에서 iCloud Drive를 켰는지 확인하세요", root, err)
	}
	abs = filepath.Join(root, filepath.Clean("/"+rel))
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", "", err
	}
	// Resolve the deepest existing ancestor and require it to stay inside.
	probe := abs
	for {
		if real, err := filepath.EvalSymlinks(probe); err == nil {
			if real != realRoot && !strings.HasPrefix(real, realRoot+string(filepath.Separator)) {
				return "", "", cliutil.Usagef("경로 %q가 iCloud 드라이브 밖을 가리킵니다", rel)
			}
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	return root, abs, nil
}

func newDriveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "drive",
		Short: "iCloud 드라이브: 파일 조회·복사 (삭제 없음)",
		Long: `~/Library/Mobile Documents/com~apple~CloudDocs 아래를 읽고 복사한다. 경로는 모두 그 폴더 기준이고
폴더 밖으로 나가는 경로(.. · 밖을 가리키는 심볼릭 링크)는 거절한다. 클라우드에만 있는 파일(.이름.icloud)은
cloud_only로 표시되고, 복사하려면 먼저 Finder에서 내려받아야 한다.
다른 앱 권한 창은 없지만 터미널에 '파일 및 폴더'·'전체 디스크 접근' 권한이 필요할 수 있다.`,
	}
	cmd.AddCommand(newDriveLsCmd(), newDriveGetCmd(), newDrivePutCmd())
	return cmd
}

func newDriveLsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ls [경로]",
		Short: "폴더의 항목 목록",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rel := ""
			if len(args) == 1 {
				rel = args[0]
			}
			_, abs, err := drivePath(cmd, "drive ls", rel)
			if err != nil {
				return err
			}
			entries, err := os.ReadDir(abs)
			if err != nil {
				return driveErr(err)
			}
			rows := []map[string]any{}
			for _, e := range entries {
				name := e.Name()
				cloud := false
				if strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".icloud") {
					name, cloud = strings.TrimSuffix(strings.TrimPrefix(name, "."), ".icloud"), true
				} else if strings.HasPrefix(name, ".") {
					continue
				}
				info, err := e.Info()
				if err != nil {
					continue
				}
				kind := "file"
				if e.IsDir() {
					kind = "dir"
				}
				rows = append(rows, map[string]any{
					"name": name, "type": kind, "size": info.Size(),
					"modified": info.ModTime().UTC().Format(time.RFC3339), "cloud_only": cloud,
				})
			}
			sort.Slice(rows, func(i, j int) bool { return fmt.Sprint(rows[i]["name"]) < fmt.Sprint(rows[j]["name"]) })
			return emitRows(cmd, rows, []column{{"TYPE", "type"}, {"SIZE", "size"}, {"MODIFIED", "modified"}, {"CLOUD", "cloud_only"}, {"NAME", "name"}})
		},
	}
}

func newDriveGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <드라이브 경로> <로컬 경로>",
		Short: "드라이브 파일을 로컬로 복사한다 (--force 덮어쓰기는 기본으로 막힘 — 허용 목록 \"drive get --force\")",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, src, err := drivePath(cmd, "drive get", args[0])
			if err != nil {
				return err
			}
			if err := checkSourceFile(src, args[0]); err != nil {
				return err
			}
			dst := args[1]
			if st, err := os.Stat(dst); err == nil && st.IsDir() {
				dst = filepath.Join(dst, filepath.Base(src))
			}
			return copyFile(cmd, "drive get", src, dst)
		},
	}
	cmd.Flags().Bool("force", false, "이미 있는 로컬 파일을 덮어쓴다")
	addYes(cmd)
	return cmd
}

func newDrivePutCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "put <로컬 경로> <드라이브 경로>",
		Short: "로컬 파일을 드라이브로 복사한다 (--force 덮어쓰기는 기본으로 막힘 — 허용 목록 \"drive put --force\")",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkSourceFile(args[0], args[0]); err != nil {
				return err
			}
			_, dst, err := drivePath(cmd, "drive put", args[1])
			if err != nil {
				return err
			}
			if st, err := os.Stat(dst); err == nil && st.IsDir() {
				dst = filepath.Join(dst, filepath.Base(args[0]))
			}
			return copyFile(cmd, "drive put", args[0], dst)
		},
	}
	cmd.Flags().Bool("force", false, "드라이브에 이미 있는 파일을 덮어쓴다")
	addYes(cmd)
	return cmd
}

func checkSourceFile(path, shown string) error {
	st, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			if _, e := os.Stat(filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".icloud")); e == nil {
				return cliutil.Usagef("%s는 클라우드에만 있습니다 — Finder에서 내려받은 뒤 다시 실행하세요", shown)
			}
			return &osa.Error{Kind: osa.KindNotFound, Op: "drive", Stderr: shown + " 없음"}
		}
		return driveErr(err)
	}
	if st.IsDir() {
		return cliutil.Usagef("%s는 폴더입니다 — 파일만 복사합니다", shown)
	}
	return nil
}

// copyFile copies src to dst. An existing dst is replaced only with --force,
// and --force is an irreversible overwrite guarded by the allow list.
func copyFile(cmd *cobra.Command, op, src, dst string) error {
	force, _ := cmd.Flags().GetBool("force")
	if _, err := os.Stat(dst); err == nil {
		if !force {
			return cliutil.Usagef("%s가 이미 있습니다 — 덮어쓰려면 --force(허용 목록 필요)", dst)
		}
		ok, err := guarded(cmd, "덮어쓴 파일은 되살릴 수 없다", dst+"를 덮어쓰시겠습니까?", "force")
		if err != nil || !ok {
			return err
		}
	}
	in, err := os.Open(src)
	if err != nil {
		return driveErr(err)
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".apple-cli-*")
	if err != nil {
		return driveErr(err)
	}
	tmpName := tmp.Name()
	n, err := io.Copy(tmp, in)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmpName)
		return driveErr(err)
	}
	if err := os.Rename(tmpName, dst); err != nil {
		os.Remove(tmpName)
		return driveErr(err)
	}
	return emitText(cmd, fmt.Sprintf("복사했습니다: %s (%d바이트)", dst, n), map[string]any{"path": dst, "bytes": n})
}

func driveErr(err error) error {
	if errors.Is(err, fs.ErrPermission) {
		return &osa.Error{Kind: osa.KindPermission, Op: "drive", App: "iCloud 드라이브", Stderr: err.Error()}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return &osa.Error{Kind: osa.KindNotFound, Op: "drive", Stderr: err.Error()}
	}
	return &osa.Error{Kind: osa.KindOSA, Op: "drive", ExitCode: -1, Err: err}
}
