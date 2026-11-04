// Package guard keeps irreversible commands (delete, merge, archive without
// unarchive, reset, force push, terraform destroy, docker rm, HTTP DELETE …)
// closed unless a person allows them by name in one shared file.
//
// The file is ~/.config/hive-cli/allow.yaml (HIVE_CLI_ALLOW_FILE changes the
// path). It maps a binary name to the command paths it may run:
//
//	github-cli:
//	  - repo delete
//	  - pr merge
//	gitlab-cli:
//	  - pipeline schedule update --unset-var
//
// A command path is the cobra path without the binary name. A single flag is
// guarded as "<path> --<flag>". Only exact matches open a command — there are
// no wildcards. A missing file means everything stays closed; a broken file is
// an error, never an implicit allow. MCP servers run the CLIs as
// subprocesses, so they follow the same file.
//
// The allow list deliberately cannot come from an environment variable or a
// flag: those are one word away from any command line.
package guard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// EnvFile names the environment variable that moves the allow file.
const EnvFile = "HIVE_CLI_ALLOW_FILE"

// Code is the string error code CLIs with string codes report for a closed
// command.
const Code = "not_allowed"

// Path returns the allow file path: $HIVE_CLI_ALLOW_FILE, else
// ~/.config/hive-cli/allow.yaml.
func Path() string {
	if p := os.Getenv(EnvFile); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "hive-cli", "allow.yaml")
	}
	return filepath.Join(home, ".config", "hive-cli", "allow.yaml")
}

// NotAllowedError reports a closed command and how to open it.
type NotAllowedError struct {
	Bin    string // binary name, e.g. github-cli
	Op     string // command path, e.g. repo delete
	Reason string // why it is irreversible, in one phrase
	Path   string // allow file path
}

func (e *NotAllowedError) Error() string {
	why := ""
	if e.Reason != "" {
		why = " — " + e.Reason
	}
	return fmt.Sprintf("%s %s는 되돌릴 수 없는 작업이라 기본으로 막혀 있습니다%s. 허용하려면 사람이 %s의 %q 목록에 %q를 넣으세요",
		e.Bin, e.Op, why, e.Path, e.Bin, e.Op)
}

// Code returns the string error code for agent envelopes.
func (e *NotAllowedError) Code() string { return Code }

// IsNotAllowed reports whether err (or an error it wraps) is a NotAllowedError.
func IsNotAllowed(err error) bool {
	var e *NotAllowedError
	return errors.As(err, &e)
}

// Check returns nil when op is allowed for bin, a *NotAllowedError when it is
// not, and another error when the allow file exists but cannot be read.
func Check(bin, op, reason string) error {
	path := Path()
	allowed, err := load(path)
	if err != nil {
		return err
	}
	for _, a := range allowed[bin] {
		if strings.TrimSpace(a) == op {
			return nil
		}
	}
	return &NotAllowedError{Bin: bin, Op: op, Reason: reason, Path: path}
}

// Op turns a cobra CommandPath ("github-cli repo delete") into the guarded
// command path ("repo delete"), optionally with a flag ("--unset-var").
func Op(commandPath string, flag ...string) string {
	parts := strings.Fields(commandPath)
	if len(parts) > 0 {
		parts = parts[1:]
	}
	for _, f := range flag {
		parts = append(parts, "--"+strings.TrimPrefix(f, "--"))
	}
	return strings.Join(parts, " ")
}

func load(path string) (map[string][]string, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("허용 목록 %s를 읽지 못했습니다: %w", path, err)
	}
	m := map[string][]string{}
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("허용 목록 %s가 올바른 YAML(바이너리 이름 → 명령 경로 목록)이 아닙니다 — 아무것도 열지 않습니다: %w", path, err)
	}
	return m, nil
}
