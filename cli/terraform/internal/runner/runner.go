// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package runner finds the installed terraform binary and runs it with the
// flags terraform-cli always adds: -chdir=<--dir>, -no-color, and -input=false
// on the subcommands that take it. TF_INPUT=0 and TF_IN_AUTOMATION=1 are set
// for every run, so subcommands without an -input flag never prompt either.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
)

// EnvBin names the environment variable that points at the terraform binary.
const EnvBin = "TERRAFORM_CLI_BIN"

// DefaultBin is looked up on PATH when neither --terraform-bin nor
// TERRAFORM_CLI_BIN is given.
const DefaultBin = "terraform"

// NotFoundError reports that the terraform binary could not be found or is not
// executable.
type NotFoundError struct {
	Bin string
	Err error
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("terraform 실행 파일 %q를 찾을 수 없습니다: https://developer.hashicorp.com/terraform/install 에서 설치해 PATH에 두거나 --terraform-bin·%s로 경로를 주세요", e.Bin, EnvBin)
}

func (e *NotFoundError) Unwrap() error { return e.Err }

// Resolve returns the terraform binary path: flagValue, else $TERRAFORM_CLI_BIN,
// else terraform on PATH.
func Resolve(flagValue string) (string, error) {
	bin := flagValue
	if bin == "" {
		bin = os.Getenv(EnvBin)
	}
	if bin == "" {
		bin = DefaultBin
	}
	path, err := exec.LookPath(bin)
	if err != nil {
		return "", &NotFoundError{Bin: bin, Err: err}
	}
	return path, nil
}

// Spec is one terraform invocation.
type Spec struct {
	// Sub is the subcommand path, e.g. {"state", "list"}.
	Sub []string
	// Input adds -input=false. Only init, plan, apply, destroy, import and
	// refresh accept it; the rest fail with "flag provided but not defined".
	Input bool
	// JSON adds -json.
	JSON bool
	// Args are the subcommand flags followed by positional arguments —
	// terraform stops parsing flags at the first positional argument.
	Args []string
}

// Runner runs terraform.
type Runner struct {
	Bin string // resolved binary path
	Dir string // --dir, passed as -chdir=<Dir>; empty means the current directory
}

// Argv returns the arguments terraform is called with for s (without the
// binary itself).
func (r *Runner) Argv(s Spec) []string {
	argv := make([]string, 0, len(s.Sub)+len(s.Args)+4)
	if r.Dir != "" {
		argv = append(argv, "-chdir="+r.Dir)
	}
	argv = append(argv, s.Sub...)
	argv = append(argv, "-no-color")
	if s.Input {
		argv = append(argv, "-input=false")
	}
	if s.JSON {
		argv = append(argv, "-json")
	}
	return append(argv, s.Args...)
}

// Result is a finished terraform run.
type Result struct {
	Argv     []string
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Capture runs s and returns its output. A non-zero exit is not an error here —
// callers decide (plan -detailed-exitcode exits 2 on success). err is non-nil
// only when terraform could not be started.
func (r *Runner) Capture(ctx context.Context, s Spec) (*Result, error) {
	var stdout, stderr bytes.Buffer
	res, err := r.run(ctx, s, &stdout, &stderr)
	if err != nil {
		return nil, err
	}
	res.Stdout, res.Stderr = stdout.Bytes(), stderr.Bytes()
	return res, nil
}

// Stream runs s with terraform's output going straight to stdout and stderr
// (human mode). Stderr is also kept in the result for the error message.
func (r *Runner) Stream(ctx context.Context, s Spec, stdout, stderr io.Writer) (*Result, error) {
	var errBuf bytes.Buffer
	res, err := r.run(ctx, s, stdout, io.MultiWriter(stderr, &errBuf))
	if err != nil {
		return nil, err
	}
	res.Stderr = errBuf.Bytes()
	return res, nil
}

func (r *Runner) run(ctx context.Context, s Spec, stdout, stderr io.Writer) (*Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	argv := r.Argv(s)
	cmd := exec.CommandContext(ctx, r.Bin, argv...)
	cmd.Env = append(os.Environ(), "TF_INPUT=0", "TF_IN_AUTOMATION=1")
	cmd.Stdout, cmd.Stderr = stdout, stderr

	// Ctrl-C reaches terraform too (same process group). terraform stops
	// gracefully and releases the state lock; terraform-cli waits for it
	// instead of exiting first and leaving it running.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)

	err := cmd.Run()
	res := &Result{Argv: argv}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		res.ExitCode = exitErr.ExitCode()
	case errors.Is(err, exec.ErrNotFound), errors.Is(err, os.ErrNotExist), errors.Is(err, os.ErrPermission):
		return nil, &NotFoundError{Bin: r.Bin, Err: err}
	default:
		return nil, fmt.Errorf("terraform을 실행하지 못했습니다: %w", err)
	}
	return res, nil
}
