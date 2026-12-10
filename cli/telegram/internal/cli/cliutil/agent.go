// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"io"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// Meta는 에이전트 모드 목록 응답의 쪽 매김 정보다.
type Meta = agent.Meta

// WriteResult는 성공 결과를 쓴다. 에이전트 모드면 {"status":"success",...} 봉투 JSON으로,
// 아니면 설정된 형식(human·json·yaml)으로 쓴다.
func WriteResult(w io.Writer, cfg *config.Config, data any, meta *Meta) error {
	if !cfg.Agent.Enabled {
		return output.Write(w, output.Format(cfg.Output.Format), data)
	}
	return agent.WriteSuccess(w, data, meta)
}
