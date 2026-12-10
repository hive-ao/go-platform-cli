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

	"github.com/hive-ao/go-platform-cli/cli/weather/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/openmeteo"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// bin은 허용 목록(allow.yaml)이 쓰는 바이너리 이름이다.
const bin = "weather-cli"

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

// notFoundError는 찾는 곳이 없을 때의 오류다(지오코딩 빈 결과).
type notFoundError struct{ Msg string }

func (e *notFoundError) Error() string { return e.Msg }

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
	var nf *notFoundError
	var api *openmeteo.APIError
	switch {
	case errors.As(err, &arg):
		return codeInvalidArgument, 3
	case errors.As(err, &nf):
		return codeNotFound, 4
	case errors.As(err, &api):
		switch api.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return codeAuth, 2
		case http.StatusNotFound:
			return codeNotFound, 4
		case http.StatusTooManyRequests:
			return codeQuota, 5
		case http.StatusBadRequest, http.StatusUnprocessableEntity:
			// 상업용 키가 틀리면 400 "The supplied API key is invalid."로 온다.
			if strings.Contains(strings.ToLower(api.Reason), "api key") {
				return codeAuth, 2
			}
			return codeInvalidArgument, 3
		}
		return codeError, 1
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
	fs := pflag.NewFlagSet("weather-cli-agent-detect", pflag.ContinueOnError)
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

// emit은 결과를 쓴다. 에이전트 모드면 JSON 봉투, json·yaml이면 그 형식, 아니면 human이
// 사람용 본문을 쓰고 그 끝에 출처 한 줄(CC BY 4.0)을 붙인다. data에는 attribution 칸이 있다.
func emit(cmd *cobra.Command, cfg *config.Config, data any, human func(io.Writer) error, m *meta) error {
	w := cmd.OutOrStdout()
	if cfg.Agent.Enabled {
		return agent.WriteSuccess(w, data, m)
	}
	switch f := output.Format(cfg.Output.Format); f {
	case output.FormatJSON, output.FormatYAML:
		return output.Write(w, f, data)
	}
	if err := human(w); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, openmeteo.Attribution)
	return err
}

// connect는 설정을 읽고 클라이언트를 만든다. 키는 없어도 된다.
func connect(cmd *cobra.Command) (*config.Config, *openmeteo.Client, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, nil, err
	}
	c := openmeteo.New(openmeteo.Options{APIKey: cfg.APIKey, BaseURL: cfg.BaseURL, Timeout: time.Duration(cfg.Timeout) * time.Second})
	return cfg, c, nil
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

// table은 사람용 표다.
type table struct {
	header []string
	rows   [][]string
}

func (t table) Header() []string { return t.header }
func (t table) Rows() [][]string { return t.rows }

func writeTable(w io.Writer, t table) error {
	return output.Write(w, output.FormatHuman, t)
}
