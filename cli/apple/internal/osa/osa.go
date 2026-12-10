// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package osa runs JXA (JavaScript for Automation) scripts through the macOS
// osascript binary and turns its failures into typed errors for the agent
// envelope. No cgo: everything goes through the osascript process.
//
// A script is a JXA source with a run(argv) function that returns a string
// (JSON). User text only ever reaches the script as argv items, never spliced
// into the source, so a subject or a note body cannot inject script code.
package osa

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
)

// EnvBin names the environment variable that points at osascript when it is
// not on PATH (tests point it at a fake).
const EnvBin = "APPLE_CLI_OSASCRIPT_BIN"

// DefaultBin is the osascript looked up on PATH.
const DefaultBin = "osascript"

// Kind classifies a failed run. The values are the agent error codes.
type Kind string

// Failure kinds.
const (
	KindOSA        Kind = "osascript"  // osascript failed (or could not start)
	KindPermission Kind = "permission" // macOS denied the automation / calendar access
	KindNotFound   Kind = "not_found"  // no such mailbox / folder / calendar / message
	KindApp        Kind = "app"        // the app is missing or cannot be launched
	KindMacOnly    Kind = "mac_only"   // not running on macOS
)

// Error is a failed run. Op is the apple-cli command path ("mail send"),
// never the argv (it carries message text).
type Error struct {
	Kind     Kind
	Op       string
	App      string // Mail · Notes · Calendar, when known
	ExitCode int    // osascript's exit code, -1 when it did not start
	Stderr   string
	Err      error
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
	case KindMacOnly:
		return "apple-cli는 macOS 전용입니다 — 이 기계(" + runtime.GOOS + ")에서는 쓸 수 없습니다"
	case KindPermission:
		return fmt.Sprintf("macOS가 %s 접근을 허용하지 않았습니다 — 시스템 설정 → 개인정보 보호 및 보안 → %s에서 이 터미널(또는 apple-cli를 실행한 앱)을 켜세요. "+
			"처음 쓸 때 뜨는 허용 창을 거절했다면 `tccutil reset AppleEvents`(캘린더는 `tccutil reset Calendar`)로 되돌린 뒤 다시 실행하세요: %s",
			appName(e.App), permissionPane(e.App), detail)
	case KindNotFound:
		return fmt.Sprintf("%s: 대상을 찾을 수 없습니다: %s", e.Op, detail)
	case KindApp:
		return fmt.Sprintf("%s 앱을 열 수 없습니다 — 설치돼 있고 이 사용자로 실행되는지 확인하세요: %s", appName(e.App), detail)
	}
	if e.ExitCode < 0 {
		return fmt.Sprintf("%s: osascript를 실행하지 못했습니다: %s", e.Op, detail)
	}
	return fmt.Sprintf("%s 실패(osascript 종료 코드 %d): %s", e.Op, e.ExitCode, detail)
}

// Unwrap returns the start failure, if any.
func (e *Error) Unwrap() error { return e.Err }

func appName(app string) string {
	if app == "" {
		return "해당 앱"
	}
	return app
}

func permissionPane(app string) string {
	switch app {
	case "Calendar":
		return "캘린더(또는 자동화 → Calendar)"
	case "iCloud 드라이브":
		return "파일 및 폴더 / 전체 디스크 접근"
	}
	return "자동화(" + appName(app) + ")"
}

// Runner runs osascript. Goos is runtime.GOOS except in tests.
type Runner struct {
	Bin  string
	Goos string
}

// New returns a Runner for the real machine: bin from the environment, else
// PATH.
func New() Runner {
	bin := os.Getenv(EnvBin)
	if bin == "" {
		bin = DefaultBin
	}
	return Runner{Bin: bin, Goos: runtime.GOOS}
}

// Script runs a JXA source with args and returns its stdout. app names the
// application the script talks to, for the permission message.
func (r Runner) Script(ctx context.Context, op, app, source string, args ...string) ([]byte, error) {
	if r.Goos != "darwin" {
		return nil, &Error{Kind: KindMacOnly, Op: op}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	argv := append([]string{"-l", "JavaScript", "-e", source, "--"}, args...)
	c := exec.CommandContext(ctx, r.Bin, argv...)
	var stdout, stderr bytes.Buffer
	c.Stdout, c.Stderr = &stdout, &stderr
	c.Stdin = nil
	if err := c.Run(); err != nil {
		return nil, classify(op, app, err, stderr.Bytes())
	}
	return stdout.Bytes(), nil
}

// JSON runs a script whose run() returns JSON and decodes it into v.
func (r Runner) JSON(ctx context.Context, op, app, source string, v any, args ...string) error {
	out, err := r.Script(ctx, op, app, source, args...)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(bytes.TrimSpace(out), v); err != nil {
		return &Error{Kind: KindOSA, Op: op, App: app, ExitCode: 0, Err: fmt.Errorf("출력을 읽지 못했습니다: %w", err)}
	}
	return nil
}

var (
	permissionPattern = regexp.MustCompile(`(?i)not authorized to send apple events|\(-1743\)|not allowed assistive|\(-25211\)|access.*(denied|not allowed)|\(-1744\)`)
	notFoundPattern   = regexp.MustCompile(`(?i)can.t get (mailbox|account|folder|note|calendar|message|object)|\(-1728\)|invalid index|no such`)
	appPattern        = regexp.MustCompile(`(?i)application can.t be found|\(-10814\)|\(-600\)|isn.t running|connection is invalid`)
)

func classify(op, app string, err error, stderr []byte) error {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		msg := err.Error()
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			msg = "osascript 실행 파일을 찾을 수 없습니다 — macOS에서만 쓸 수 있습니다"
		}
		return &Error{Kind: KindOSA, Op: op, App: app, ExitCode: -1, Err: errors.New(msg)}
	}
	tail := Tail(stderr)
	kind := KindOSA
	switch {
	case permissionPattern.MatchString(tail):
		kind = KindPermission
	case notFoundPattern.MatchString(tail):
		kind = KindNotFound
	case appPattern.MatchString(tail):
		kind = KindApp
	}
	return &Error{Kind: kind, Op: op, App: app, ExitCode: exitErr.ExitCode(), Stderr: tail}
}

// Tail returns the last 10 non-empty lines of b (at most 1,500 bytes).
func Tail(b []byte) string {
	const maxLines, maxBytes = 10, 1500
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
