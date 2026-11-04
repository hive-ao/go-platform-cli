// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package runner runs the installed docker binary and turns its failures into
// typed errors (daemon down, object not found, docker failed) for the agent
// envelope.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// EnvBin names the environment variable that points at the docker binary when
// --docker-bin is not given.
const EnvBin = "DOCKER_CLI_DOCKER_BIN"

// DefaultBin is the docker binary looked up on PATH when neither --docker-bin
// nor DOCKER_CLI_DOCKER_BIN is set.
const DefaultBin = "docker"

// Kind classifies a failed docker run. The values are the agent error codes.
type Kind string

// Failure kinds.
const (
	KindDocker   Kind = "docker"    // docker exited non-zero (or could not start)
	KindNotFound Kind = "not_found" // no such container/image/volume/network
	KindDaemon   Kind = "daemon"    // cannot connect to the Docker daemon
)

// Error is a failed docker run. Op is the docker-cli command path ("ps",
// "compose up") — never the full argv, which may carry -e values.
type Error struct {
	Kind     Kind
	Op       string
	ExitCode int    // docker's exit code: -1 when it did not start, 0 when its output could not be parsed
	Stderr   string // last lines of docker's stderr
	Err      error  // start failure, when docker did not run
}

func (e *Error) Error() string {
	detail := e.Stderr
	if detail == "" && e.Err != nil {
		detail = e.Err.Error()
	}
	if detail == "" {
		detail = "(stderr 없음)"
	}
	switch e.Kind {
	case KindDaemon:
		return fmt.Sprintf("Docker 데몬에 연결할 수 없습니다 — 데몬이 떠 있는지, DOCKER_HOST·docker context가 맞는지 확인하세요: %s", detail)
	case KindNotFound:
		return fmt.Sprintf("docker %s: 대상을 찾을 수 없습니다: %s", e.Op, detail)
	}
	if e.ExitCode == 0 && e.Err != nil {
		return fmt.Sprintf("docker %s 출력을 읽지 못했습니다: %s", e.Op, detail)
	}
	if e.ExitCode < 0 {
		return fmt.Sprintf("docker %s를 실행하지 못했습니다: %s", e.Op, detail)
	}
	return fmt.Sprintf("docker %s 실패(종료 코드 %d): %s", e.Op, e.ExitCode, detail)
}

// Unwrap returns the start failure, if any.
func (e *Error) Unwrap() error { return e.Err }

// Resolve picks the docker binary: flag > DOCKER_CLI_DOCKER_BIN > "docker".
func Resolve(flagBin string) string {
	if flagBin != "" {
		return flagBin
	}
	if env := os.Getenv(EnvBin); env != "" {
		return env
	}
	return DefaultBin
}

// Runner runs one docker binary. Stdin is never attached: docker-cli does not
// open interactive sessions (no -i/-t).
type Runner struct {
	Bin string
}

// Result is the captured output of a successful run.
type Result struct {
	Stdout []byte
	Stderr []byte
}

// Capture runs docker args and returns its output. A non-zero exit becomes an
// *Error.
func (r Runner) Capture(ctx context.Context, op string, args []string) (Result, error) {
	var stdout, stderr bytes.Buffer
	c := r.command(ctx, args)
	c.Stdout = &stdout
	c.Stderr = &stderr
	if err := c.Run(); err != nil {
		return Result{}, r.classify(op, err, stderr.Bytes())
	}
	return Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}, nil
}

// Stream runs docker args with its output going to stdout and stderr as it
// comes (human mode). The tail of stderr is kept to classify a failure.
func (r Runner) Stream(ctx context.Context, op string, args []string, stdout, stderr io.Writer) error {
	tail := &tailBuffer{max: 64 << 10}
	c := r.command(ctx, args)
	c.Stdout = stdout
	c.Stderr = io.MultiWriter(stderr, tail)
	if err := c.Run(); err != nil {
		return r.classify(op, err, tail.Bytes())
	}
	return nil
}

func (r Runner) command(ctx context.Context, args []string) *exec.Cmd {
	if ctx == nil {
		ctx = context.Background()
	}
	c := exec.CommandContext(ctx, r.Bin, args...)
	c.Stdin = nil
	return c
}

var (
	// daemonPattern matches docker's "cannot reach the daemon" messages across
	// versions (≤28: "Cannot connect to the Docker daemon …", 29: "failed to
	// connect to the docker API …", Windows: "error during connect", socket
	// permission: "… trying to connect to the Docker daemon socket").
	daemonPattern = regexp.MustCompile(`(?i)cannot connect to the docker daemon|failed to connect to the docker api|is the docker daemon running|error during connect|trying to connect to the docker daemon socket`)
	// notFoundPattern matches a missing container/image/volume/network/object
	// or compose service.
	notFoundPattern = regexp.MustCompile(`(?i)no such (container|image|object|volume|network|service)|(network|volume) \S+ not found`)
)

func (r Runner) classify(op string, err error, stderr []byte) error {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		msg := err.Error()
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			msg = fmt.Sprintf("docker 실행 파일을 찾을 수 없습니다(%s) — PATH에 docker를 설치하거나 --docker-bin·%s로 경로를 주세요", r.Bin, EnvBin)
		}
		return &Error{Kind: KindDocker, Op: op, ExitCode: -1, Err: errors.New(msg)}
	}
	tail := Tail(stderr)
	kind := KindDocker
	switch {
	case daemonPattern.MatchString(tail):
		kind = KindDaemon
	case notFoundPattern.MatchString(tail):
		kind = KindNotFound
	}
	return &Error{Kind: kind, Op: op, ExitCode: exitErr.ExitCode(), Stderr: tail}
}

// Tail returns the last 20 non-empty lines of b (at most 2,000 bytes),
// trimmed — what an error message carries of docker's stderr.
func Tail(b []byte) string {
	const maxLines, maxBytes = 20, 2000
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var keep []string
	for i := len(lines) - 1; i >= 0 && len(keep) < maxLines; i-- {
		if l := strings.TrimRight(lines[i], "\r "); l != "" {
			keep = append([]string{l}, keep...)
		}
	}
	s := strings.Join(keep, "\n")
	if len(s) > maxBytes {
		s = "…" + s[len(s)-maxBytes:]
	}
	return s
}

// tailBuffer keeps the last max bytes written to it.
type tailBuffer struct {
	max int
	buf []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if over := len(t.buf) - t.max; over > 0 {
		t.buf = t.buf[over:]
	}
	return len(p), nil
}

func (t *tailBuffer) Bytes() []byte { return t.buf }
