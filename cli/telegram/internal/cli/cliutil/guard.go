// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// BinName은 공용 허용 목록(pkg/guard)에서 이 CLI의 이름이다.
const BinName = "telegram-cli"

// Guard는 되돌릴 수 없는 명령을 사람이 ~/.config/hive-cli/allow.yaml에 넣어 두기 전까지 닫아 둔다.
// RunE 맨 앞에서 — 프롬프트·API 호출보다 먼저 — 부른다.
func Guard(cmd *cobra.Command, reason string, flag ...string) error {
	return guard.Check(BinName, guard.Op(cmd.CommandPath(), flag...), reason)
}
