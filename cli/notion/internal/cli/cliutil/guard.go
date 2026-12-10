// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// Bin은 허용 목록(allow.yaml)에서 이 CLI를 가리키는 이름이다.
const Bin = "notion-cli"

// Guard는 되돌릴 수 없는(삭제 성격의) 명령의 맨 앞에서 부른다. 사람이 allow.yaml의
// notion-cli 목록에 명령 경로(예: "page archive")를 넣어 둔 때만 nil이다.
//
// flag를 주면 허용 항목이 "database update --remove-property"처럼 명령 경로 뒤에 붙는다 —
// 한 명령의 위험한 용법만 따로 여는 데 쓴다.
func Guard(cmd *cobra.Command, reason string, flag ...string) error {
	return guard.Check(Bin, guard.Op(cmd.CommandPath(), flag...), reason)
}

// Confirmed는 --yes 또는 --agent일 때 true다. 열린 보관 명령의 확인 프롬프트를 건너뛰는 기준이다.
func Confirmed(cmd *cobra.Command) bool {
	yes, _ := cmd.Flags().GetBool("yes")
	agent, _ := cmd.Flags().GetBool("agent")
	return yes || agent
}

// Confirm은 허용 목록으로 열린 보관 명령의 확인이다. what을(를) 보관한다고 묻는다.
// 보관이 아닌 일은 ConfirmAction으로 하는 일을 직접 적는다.
func Confirm(cmd *cobra.Command, what string) error {
	return ConfirmAction(cmd, what+"을(를) 보관합니다")
}

// ConfirmAction은 허용 목록으로 열린 명령이 하려는 일(마침표 없는 한 문장, 예: "속성 X을(를) 지웁니다")을
// 보이고 확인한다. --yes·--agent면 묻지 않고, 터미널이 아니면 --yes가 필요하다는 *ArgError,
// 터미널이면 y/N을 묻는다.
func ConfirmAction(cmd *cobra.Command, doing string) error {
	if Confirmed(cmd) {
		return nil
	}
	in, ok := cmd.InOrStdin().(*os.File)
	if !ok || !isTerminal(int(in.Fd())) {
		return &ArgError{Err: errors.New("확인할 수 없습니다 — 비대화형이면 --yes를 주세요")}
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "%s. 계속할까요? [y/N] ", doing)
	line, _ := bufio.NewReader(in).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
		return &ArgError{Err: errors.New("취소했습니다")}
	}
	return nil
}

// isTerminal은 표준 입력이 터미널인지 가르는 함수다. 시험만 SetTerminalForTest로 바꾼다.
var isTerminal = term.IsTerminal

// SetTerminalForTest는 run이 끝날 때까지 모든 입력을 터미널로(또는 아니게) 본다. 시험 바이너리 밖에서는 패닉이다.
func SetTerminalForTest(is bool) (restore func()) {
	if !testing.Testing() {
		panic("cliutil.SetTerminalForTest called outside a test binary")
	}
	prev := isTerminal
	isTerminal = func(int) bool { return is }
	return func() { isTerminal = prev }
}

// AddYesFlag는 보관 명령에 --yes를 등록한다.
func AddYesFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("yes", false, "확인 프롬프트를 건너뛴다")
}
