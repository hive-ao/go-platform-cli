// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/brave/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/brave"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// bin은 허용 목록(allow.yaml)이 쓰는 바이너리 이름이다.
const bin = "brave-cli"

// 에이전트 오류 봉투의 코드.
const (
	codeAuth            = "auth"
	codeNotFound        = "not_found"
	codeQuota           = "quota"
	codeInvalidArgument = "invalid_argument"
	codeTimeout         = "timeout"
	codeNetwork         = "network"
	codeError           = "error"
)

// argError는 잘못된 입력·설정이다.
type argError struct{ Err error }

func (e *argError) Error() string { return e.Err.Error() }
func (e *argError) Unwrap() error { return e.Err }

func argf(format string, a ...any) error { return &argError{Err: fmt.Errorf(format, a...)} }

// printAgentError는 오류를 JSON 봉투로 쓴다.
func printAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// exitCode는 종료 코드다: 2=auth(·허용 목록 거절), 3=invalid_argument, 4=not_found,
// 5=quota(호출 한도), 6=network·timeout, 1=그 밖.
func exitCode(err error) int {
	_, c := classify(err)
	return c
}

func classify(err error) (string, int) {
	if errors.Is(err, configsrc.ErrReadOnly) {
		return codeInvalidArgument, 2
	}
	if guard.IsNotAllowed(err) {
		return guard.Code, 2
	}
	var ge interface{ Code() string }
	if errors.As(err, &ge) && ge.Code() == guard.Code {
		return guard.Code, 2
	}
	var arg *argError
	var api *brave.APIError
	switch {
	case errors.As(err, &arg):
		return codeInvalidArgument, 3
	case errors.As(err, &api):
		switch api.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return codeAuth, 2
		case http.StatusNotFound:
			return codeNotFound, 4
		case http.StatusTooManyRequests:
			return codeQuota, 5
		case http.StatusBadRequest, http.StatusUnprocessableEntity:
			return codeInvalidArgument, 3
		}
		return codeError, 1
	}
	if errors.Is(err, brave.ErrTokenRequired) {
		return codeAuth, 2
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return codeTimeout, 6
	}
	var ne net.Error
	if errors.As(err, &ne) {
		if ne.Timeout() {
			return codeTimeout, 6
		}
		return codeNetwork, 6
	}
	return codeError, 1
}

// resolveAgentMode는 명령이 실행되기 전에 에이전트 모드인지 정한다(플래그·환경·설정).
func resolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("brave-cli-agent-detect", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	fs.String("config", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		return false
	}
	cfg, err := config.Load(fs)
	if err != nil {
		a, _ := fs.GetBool("agent")
		return a
	}
	return cfg.Agent.Enabled
}

// meta는 에이전트 응답의 목록 정보다.
type meta = agent.Meta

// writeResult는 결과를 쓴다. 에이전트 모드면 JSON 봉투, 아니면 설정된 형식이다.
func writeResult(w io.Writer, cfg *config.Config, data any, m *meta) error {
	if !cfg.Agent.Enabled {
		return output.Write(w, output.Format(cfg.Output.Format), data)
	}
	return agent.WriteSuccess(w, data, m)
}

// connect는 설정을 읽고 클라이언트를 만든다. 토큰이 없으면 안내와 함께 auth 오류다.
func connect(cmd *cobra.Command) (*config.Config, *brave.Client, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, nil, err
	}
	if cfg.Token == "" {
		return nil, nil, fmt.Errorf("%w — 'brave-cli auth login' 또는 %s 환경변수로 구독 토큰을 지정하세요", brave.ErrTokenRequired, config.TokenEnv)
	}
	c, err := brave.New(brave.Options{Token: cfg.Token, BaseURL: cfg.BaseURL, Timeout: time.Duration(cfg.Timeout) * time.Second})
	if err != nil {
		return nil, nil, err
	}
	return cfg, c, nil
}

// run은 조회 명령의 공통 몸통이다: 연결하고 제한 시간을 걸어 fn을 부른 뒤 결과를 쓴다.
func run(cmd *cobra.Command, fn func(ctx context.Context, cfg *config.Config, c *brave.Client) (any, *meta, error)) error {
	cfg, c, err := connect(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(cfg.Timeout)*time.Second)
	defer cancel()
	data, m, err := fn(ctx, cfg, c)
	if err != nil {
		return err
	}
	return writeResult(cmd.OutOrStdout(), cfg, data, m)
}

// rl은 한도 정보가 비어 있으면 nil을 돌려 출력에서 뺀다.
func rl(r brave.RateLimit) *brave.RateLimit {
	if r == (brave.RateLimit{}) {
		return nil
	}
	return &r
}

// clip은 표에 넣을 한 줄 문자열을 n 글자로 줄인다.
func clip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}
