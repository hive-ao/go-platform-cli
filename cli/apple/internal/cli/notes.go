// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/apple/internal/cli/cliutil"
)

func newNotesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "notes",
		Short: "Notes 앱: 폴더·메모 읽기, 쓰기",
		Long:  "Notes 앱을 osascript로 부른다. 처음 쓸 때 macOS가 Notes 제어 허용 창을 띄운다. 삭제 명령은 없다.",
	}
	cmd.AddCommand(newNotesFoldersCmd(), newNotesListCmd(), newNotesGetCmd(), newNotesCreateCmd(), newNotesAppendCmd())
	return cmd
}

func newNotesFoldersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "folders",
		Short: "메모 폴더와 메모 수",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rows, err := scriptRows(cmd, "notes folders", "Notes", notesFoldersJS)
			if err != nil {
				return err
			}
			return emitRows(cmd, rows, []column{{"FOLDER", "folder"}, {"NOTES", "notes"}, {"ID", "id"}})
		},
	}
}

func newNotesListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "메모 목록",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			folder, _ := cmd.Flags().GetString("folder")
			limit, _ := cmd.Flags().GetInt("limit")
			if err := checkLimit(limit); err != nil {
				return err
			}
			rows, err := scriptRows(cmd, "notes list", "Notes", notesListJS, folder, strconv.Itoa(limit))
			if err != nil {
				return err
			}
			return emitRows(cmd, rows, []column{{"FOLDER", "folder"}, {"MODIFIED", "modified"}, {"NAME", "name"}, {"ID", "id"}})
		},
	}
	cmd.Flags().String("folder", "", "폴더 이름 (없으면 모든 폴더)")
	cmd.Flags().Int("limit", 50, "가져올 개수 (1~500)")
	return cmd
}

func newNotesGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "메모 한 개 (본문 텍스트·HTML)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(args[0]) == "" {
				return cliutil.Usagef("메모 id가 비었습니다")
			}
			doc, err := scriptDoc(cmd, "notes get", "Notes", notesGetJS, args[0])
			if err != nil {
				return err
			}
			return emitText(cmd, fmt.Sprint(doc["text"]), doc)
		},
	}
}

func newNotesCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "새 메모를 만든다",
		Long:  "제목은 첫 줄 제목이 된다. 본문은 --body, 또는 --body-file(- 는 stdin). 일반 텍스트이며 HTML로 이스케이프된다.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			folder, _ := cmd.Flags().GetString("folder")
			title, _ := cmd.Flags().GetString("title")
			bodyText, _ := cmd.Flags().GetString("body")
			bodyFile, _ := cmd.Flags().GetString("body-file")
			if strings.TrimSpace(title) == "" {
				return cliutil.Usagef("--title이 필요합니다")
			}
			body, err := readBody(cmd, bodyText, bodyFile)
			if err != nil {
				return err
			}
			doc, err := scriptDoc(cmd, "notes create", "Notes", notesCreateJS, folder, title, body)
			if err != nil {
				return err
			}
			return emitText(cmd, "만들었습니다: "+fmt.Sprint(doc["id"]), doc)
		},
	}
	cmd.Flags().String("folder", "", "폴더 이름 (없으면 첫 폴더)")
	cmd.Flags().String("title", "", "제목")
	cmd.Flags().String("body", "", "본문")
	cmd.Flags().String("body-file", "", "본문 파일 (- 는 stdin)")
	return cmd
}

func newNotesAppendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "append <id>",
		Short: "기존 메모 끝에 글을 덧붙인다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text, _ := cmd.Flags().GetString("text")
			file, _ := cmd.Flags().GetString("text-file")
			body, err := readBody(cmd, text, file)
			if err != nil {
				return err
			}
			if strings.TrimSpace(body) == "" {
				return cliutil.Usagef("덧붙일 글(--text 또는 --text-file)이 필요합니다")
			}
			doc, err := scriptDoc(cmd, "notes append", "Notes", notesAppendJS, args[0], body)
			if err != nil {
				return err
			}
			return emitText(cmd, "덧붙였습니다: "+args[0], doc)
		},
	}
	cmd.Flags().String("text", "", "덧붙일 글")
	cmd.Flags().String("text-file", "", "덧붙일 글 파일 (- 는 stdin)")
	return cmd
}
