// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
)

// Connect는 설정을 읽고 클라이언트를 만든다. 토큰이 없으면 요청 전에 *AuthError다.
func Connect(owner *cobra.Command) (*config.Config, *notion.Client, error) {
	cfg, err := config.Load(owner.Flags())
	if err != nil {
		return nil, nil, err
	}
	p := cfg.Profile
	if p.Token == "" {
		return nil, nil, &AuthError{Err: fmt.Errorf("프로필 %q에 토큰이 없습니다 — 'notion-cli auth login' 또는 NOTION_CLI_TOKEN으로 지정하세요", cfg.ProfileName)}
	}
	c, err := notion.New(notion.Options{
		BaseURL: p.URL,
		Token:   p.Token,
		Version: p.Version,
		Timeout: time.Duration(p.Timeout) * time.Second,
	})
	if err != nil {
		return nil, nil, &ArgError{Err: err}
	}
	return cfg, c, nil
}

// Timeout은 프로필 시간 상한을 건 컨텍스트다. 쪽 매김으로 여러 번 부르는 명령도 전체에 한 번 건다.
func Timeout(cfg *config.Config, parent context.Context) (context.Context, context.CancelFunc) {
	d := time.Duration(cfg.Profile.Timeout) * time.Second
	if d <= 0 {
		d = 30 * time.Second
	}
	if parent == nil {
		parent = context.Background()
	}
	return context.WithTimeout(parent, d)
}

// Run은 조회·쓰기 명령의 공통 몸통이다: 연결 → 컨텍스트 → fn → 결과 출력.
func Run(cmd *cobra.Command, fn func(ctx context.Context, c *notion.Client) (data any, meta *Meta, err error)) error {
	cfg, c, err := Connect(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := Timeout(cfg, cmd.Context())
	defer cancel()
	data, meta, err := fn(ctx, c)
	if err != nil {
		return err
	}
	return WriteResult(cmd.OutOrStdout(), cfg, data, meta)
}

// AddPageFlags는 목록 명령의 --limit·--all·--cursor를 등록한다.
func AddPageFlags(cmd *cobra.Command) {
	cmd.Flags().Int("limit", 100, "받을 최대 개수 (--all이 아니면 한 번에 받는다, 최대 100)")
	cmd.Flags().Bool("all", false, "다음 쪽이 없을 때까지 모두 받는다 (--limit이 있으면 그 개수까지)")
	cmd.Flags().String("cursor", "", "이어 받을 위치 (앞 응답의 next_cursor)")
}

// FetchList는 목록 명령의 쪽 매김 규칙을 적용한다. fetch가 한 쪽을 받는다.
func FetchList(cmd *cobra.Command, fetch func(notion.Page) (*notion.List, error)) (any, *Meta, error) {
	limit, _ := cmd.Flags().GetInt("limit")
	all, _ := cmd.Flags().GetBool("all")
	cursor, _ := cmd.Flags().GetString("cursor")
	var l *notion.List
	var err error
	if all {
		if cursor != "" {
			return nil, nil, &ArgError{Err: errors.New("--all은 --cursor와 함께 쓸 수 없습니다")}
		}
		if cmd.Flags().Changed("limit") {
			l, err = notion.Collect(limit, fetch)
		} else {
			l, err = notion.Collect(0, fetch)
		}
	} else {
		if limit < 1 || limit > 100 {
			return nil, nil, &ArgError{Err: errors.New("--limit은 1~100이어야 합니다 (더 받으려면 --all)")}
		}
		l, err = fetch(notion.Page{Cursor: cursor, Size: limit})
	}
	if err != nil {
		return nil, nil, err
	}
	return NewListData(l), ListMeta(l), nil
}

// JSONArg는 --properties 같은 JSON 인자를 읽는다. "@파일"이면 파일, "-"이면 표준 입력, 아니면 값 자체다.
// 비어 있으면 (nil, nil). JSON이 아니면 *ArgError다.
func JSONArg(name, v string, stdin io.Reader) (json.RawMessage, error) {
	if v == "" {
		return nil, nil
	}
	var b []byte
	var err error
	switch {
	case v == "-":
		b, err = io.ReadAll(stdin)
	case strings.HasPrefix(v, "@"):
		b, err = os.ReadFile(v[1:])
	default:
		b = []byte(v)
	}
	if err != nil {
		return nil, &ArgError{Err: fmt.Errorf("--%s를 읽지 못했습니다: %w", name, err)}
	}
	if !json.Valid(b) {
		return nil, &ArgError{Err: fmt.Errorf("--%s가 올바른 JSON이 아닙니다", name)}
	}
	return json.RawMessage(b), nil
}

// ObjectArg는 JSONArg 결과가 JSON 객체여야 할 때 map으로 푼다.
func ObjectArg(name, v string, stdin io.Reader) (map[string]any, error) {
	raw, err := JSONArg(name, v, stdin)
	if err != nil || raw == nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, &ArgError{Err: fmt.Errorf("--%s는 JSON 객체여야 합니다", name)}
	}
	return m, nil
}

// TextRich는 글 한 줄을 Notion rich_text 배열 한 조각으로 만든다.
func TextRich(s string) json.RawMessage {
	b, _ := json.Marshal(map[string]any{"type": "text", "text": map[string]any{"content": s}})
	return b
}
