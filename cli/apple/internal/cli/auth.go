// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/apple/internal/osa"
)

const permissionGuide = `apple-cli에는 계정 키가 없다 — 인증은 맥의 권한이다.
- 처음 쓸 때 macOS가 "'터미널'이(가) 'Mail'을(를) 제어하려고 합니다" 같은 허용 창을 앱마다 한 번 띄운다. 허용을 누른다.
- 거절했거나 창이 안 뜨면: 시스템 설정 → 개인정보 보호 및 보안 → 자동화에서 이 터미널(또는 apple-cli를 실행한 앱)의 Mail·Notes·Calendar를 켠다.
  캘린더는 같은 설정의 '캘린더' 항목도 본다. 창을 다시 보려면 'tccutil reset AppleEvents'(캘린더는 'tccutil reset Calendar') 후 다시 실행한다.
- iCloud 드라이브는 터미널의 '파일 및 폴더'(또는 '전체 디스크 접근') 권한이 필요할 수 있다.
- 검사하는 동안 Mail·Notes·Calendar 앱이 실행된다.`

var probes = []struct{ app, script string }{
	{"Mail", mailProbe}, {"Notes", notesProbe}, {"Calendar", calendarProbe},
}

// probeAll touches each app once (which is what makes macOS ask for the
// permission) and the iCloud Drive folder. A non-macOS machine is an error;
// every other failure is a row.
func probeAll(cmd *cobra.Command, op string) ([]map[string]any, error) {
	rows := []map[string]any{}
	for _, p := range probes {
		_, err := newRunner().Script(cmd.Context(), op, p.app, p.script)
		row := map[string]any{"app": p.app, "ok": err == nil, "status": "ok"}
		if err != nil {
			var oe *osa.Error
			if errors.As(err, &oe) && oe.Kind == osa.KindMacOnly {
				return nil, err
			}
			row["status"] = "error"
			row["detail"] = err.Error()
			if errors.As(err, &oe) {
				row["status"] = string(oe.Kind)
				if oe.Kind == osa.KindPermission {
					row["hint"] = "시스템 설정 → 개인정보 보호 및 보안 → 자동화에서 " + p.app + "를 켜세요"
				}
			}
		}
		rows = append(rows, row)
	}
	row := map[string]any{"app": "iCloud 드라이브", "ok": true, "status": "ok"}
	if root, err := driveRoot(); err != nil {
		row["ok"], row["status"], row["detail"] = false, "error", err.Error()
	} else if _, err := os.ReadDir(root); err != nil {
		row["ok"], row["detail"] = false, err.Error()
		row["status"] = "not_found"
		if os.IsPermission(err) {
			row["status"] = "permission"
			row["hint"] = "터미널에 '파일 및 폴더' 또는 '전체 디스크 접근' 권한을 주세요"
		}
	}
	return append(rows, row), nil
}

func emitProbe(cmd *cobra.Command, rows []map[string]any) error {
	return emitRows(cmd, rows, []column{{"APP", "app"}, {"STATUS", "status"}, {"HINT", "hint"}})
}

func newVerifyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "verify",
		Short: "앱별 맥 권한(자동화·캘린더·파일)이 허용됐는지 검사하고 고치는 방법을 안내",
		Long:  "Mail·Notes·Calendar를 한 번씩 건드려 보고 iCloud 드라이브 폴더를 읽어 본다. 처음이면 macOS 허용 창이 뜬다.\n\n" + permissionGuide,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rows, err := probeAll(cmd, "verify")
			if err != nil {
				return err
			}
			if err := emitProbe(cmd, rows); err != nil {
				return err
			}
			for _, r := range rows {
				if r["ok"] == false && !agentOrJSON(cmd) {
					fmt.Fprintln(cmd.ErrOrStderr(), "\n"+permissionGuide)
					break
				}
			}
			return nil
		},
	}
}

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "맥 권한 확인 (계정 키는 없다)",
		Long:  permissionGuide,
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "login",
			Short: "앱마다 허용 창을 띄워 권한을 받는다 (verify와 같은 검사)",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				rows, err := probeAll(cmd, "auth login")
				if err != nil {
					return err
				}
				return emitProbe(cmd, rows)
			},
		},
		&cobra.Command{
			Use:   "status",
			Short: "권한 상태 (아직 한 번도 허용을 묻지 않은 앱은 이때 허용 창이 뜬다)",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				rows, err := probeAll(cmd, "auth status")
				if err != nil {
					return err
				}
				return emitProbe(cmd, rows)
			},
		},
		&cobra.Command{
			Use:   "logout",
			Short: "권한을 거두는 방법을 알려 준다 (apple-cli는 맥 설정을 바꾸지 않는다)",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				text := "apple-cli에는 저장된 로그인이 없어 지울 것이 없다. 권한을 거두려면 시스템 설정 → 개인정보 보호 및 보안 → 자동화·캘린더에서\n" +
					"이 터미널의 항목을 끄거나, 직접 'tccutil reset AppleEvents' · 'tccutil reset Calendar'를 실행한다."
				return emitText(cmd, text, map[string]any{"revoked": false, "message": strings.ReplaceAll(text, "\n", " ")})
			},
		},
	)
	return cmd
}

func agentOrJSON(cmd *cobra.Command) bool {
	a, _ := cmd.Flags().GetBool("agent")
	j, _ := cmd.Flags().GetBool("json")
	return a || j
}
