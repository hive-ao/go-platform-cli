// Package passthrough forwards "<service> <operation>" pairs that have no typed
// aws-ro-cli command to the official aws CLI v2, after Check keeps risky
// operations out and with the aws-ro-cli profile as the only credential.
//
// @author Seok Kyun. Choi.
// @since 2026-11-12
package passthrough

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/agent"
)

// Binary is the official CLI looked up on PATH.
const Binary = "aws"

const installHint = "공식 aws CLI v2가 필요합니다 — PATH에 aws가 없습니다. https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html 에서 설치하세요"

// ownFlags are aws-ro-cli's own flags; they are never forwarded. The value is
// whether the flag takes a value.
var ownFlags = map[string]bool{
	"--config": true, "--profile": true, "--region": true, "--timeout": true,
	"--json": false, "--yaml": false, "--agent": false,
}

// IO carries the streams a run writes to.
type IO struct {
	Out, Err io.Writer
}

type parsed struct {
	service, op string
	forward     []string
	own         map[string]string // own flag -> value ("true" for booleans)
}

// parse splits args into the service, the operation, aws-ro-cli's own flags and
// the rest to forward. ok is false when two positionals do not come before the
// first unknown flag.
func parse(args []string) (p parsed, ok bool) {
	p.own = map[string]string{}
	rest := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if rest {
			p.forward = append(p.forward, a)
			continue
		}
		if a == "--" {
			rest = true
			p.forward = append(p.forward, a)
			continue
		}
		name := flagName(a)
		if takesValue, own := ownFlags[name]; own && strings.HasPrefix(a, "--") {
			switch {
			case strings.Contains(a, "="):
				p.own[name] = a[len(name)+1:]
			case takesValue:
				if i+1 >= len(args) {
					return p, false
				}
				i++
				p.own[name] = args[i]
			default:
				p.own[name] = "true"
			}
			continue
		}
		if strings.HasPrefix(a, "-") {
			if p.op == "" {
				return p, false
			}
			p.forward = append(p.forward, a)
			continue
		}
		switch {
		case p.service == "":
			p.service = a
		case p.op == "":
			p.op = a
		default:
			p.forward = append(p.forward, a)
		}
	}
	return p, p.service != "" && p.op != ""
}

// Matches reports whether args are a "<service> <operation>" pair for the
// official aws CLI: no typed command of root answers it. A typed command wins
// when its name is the service and it is a leaf or has a subcommand named like
// the operation; aws-ro-cli's config, help and completion are never forwarded.
func Matches(root *cobra.Command, args []string) bool {
	p, ok := parse(args)
	if !ok {
		return false
	}
	switch p.service {
	case "config", "help", "completion", "version":
		return false
	}
	for _, c := range root.Commands() {
		if c.Name() != p.service {
			continue
		}
		if !c.HasSubCommands() {
			return false
		}
		for _, s := range c.Commands() {
			if s.Name() == p.op {
				return false
			}
		}
		return true
	}
	return true
}

// Run forwards args (see Matches) to aws. Human mode streams aws's own output
// and exit code; agent mode (--agent or AWS_RO_CLI_AGENT_MODE) runs aws with
// --output json and writes the result in the agent envelope.
func Run(ctx context.Context, args []string, std IO) error {
	p, ok := parse(args)
	if !ok {
		return &cliutil.ArgError{Err: errors.New("aws 작업은 <서비스> <작업> 형식이어야 합니다")}
	}
	if err := Check(p.service, p.op, p.forward); err != nil {
		return err
	}
	bin, err := exec.LookPath(Binary)
	if err != nil {
		return &cliutil.CodedError{Code: cliutil.CodeError, Message: installHint}
	}

	fs := pflag.NewFlagSet("aws-ro-cli", pflag.ContinueOnError)
	fs.SetOutput(nopWriter{})
	cliutil.AddGlobalFlags(fs)
	for name, v := range p.own {
		if err := fs.Set(strings.TrimPrefix(name, "--"), v); err != nil {
			return &cliutil.ArgError{Err: fmt.Errorf("%s: %w", name, err)}
		}
	}
	opts, err := cliutil.Credentials(fs)
	if err != nil {
		return err
	}
	timeout, _ := fs.GetDuration("timeout")
	if timeout <= 0 {
		timeout = cliutil.DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	agentMode := cliutil.ResolveAgentMode(args)
	asJSON, _ := fs.GetBool("json")
	asYAML, _ := fs.GetBool("yaml")

	argv := append([]string{p.service, p.op}, p.forward...)
	switch {
	case agentMode:
		argv = append(stripOutput(argv), "--output", "json")
	case asJSON && !hasFlag(argv, "--output"):
		argv = append(argv, "--output", "json")
	case asYAML && !hasFlag(argv, "--output"):
		argv = append(argv, "--output", "yaml")
	}

	cmd := exec.CommandContext(ctx, bin, argv...)
	cmd.Env = childEnv(os.Environ(), opts.AccessKeyID, opts.SecretAccessKey, opts.Region)

	if !agentMode {
		cmd.Stdout, cmd.Stderr = std.Out, std.Err
		return exitStatus(ctx, cmd.Run())
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return &cliutil.CodedError{Code: cliutil.CodeTimeout, Message: "aws " + p.service + " " + p.op + " 제한 시간(" + timeout.String() + ")을 넘었습니다"}
		}
		return classifyStderr(stderr.String(), err)
	}
	return writeAgent(std.Out, stdout.Bytes())
}

type nopWriter struct{}

func (nopWriter) Write(b []byte) (int, error) { return len(b), nil }

// exitStatus turns a non-zero aws exit into an error that carries the same
// exit code and prints nothing more (aws already wrote its message).
func exitStatus(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return &cliutil.CodedError{Code: cliutil.CodeTimeout, Message: "aws 제한 시간을 넘었습니다"}
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return &cliutil.ExitStatusError{Code: ee.ExitCode()}
	}
	return err
}

func writeAgent(w io.Writer, out []byte) error {
	trimmed := bytes.TrimSpace(out)
	var data any
	switch {
	case len(trimmed) == 0:
		data = map[string]any{}
	case json.Valid(trimmed):
		data = json.RawMessage(trimmed)
	default:
		data = string(trimmed)
	}
	return agent.WriteSuccess(w, data, nil)
}

// stripOutput drops the caller's --output so agent mode can force json.
func stripOutput(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--output":
			i++
		case strings.HasPrefix(args[i], "--output="):
		default:
			out = append(out, args[i])
		}
	}
	return out
}

// childEnv is the environment aws runs with: everything except AWS_* from env,
// plus the aws-ro-cli profile's key and region. aws config and credentials
// files, the pager and the instance metadata service are switched off so no
// other credential source can answer.
func childEnv(env []string, keyID, secret, region string) []string {
	out := make([]string, 0, len(env)+10)
	for _, e := range env {
		if !strings.HasPrefix(strings.ToUpper(e), "AWS_") {
			out = append(out, e)
		}
	}
	return append(out,
		"AWS_ACCESS_KEY_ID="+keyID,
		"AWS_SECRET_ACCESS_KEY="+secret,
		"AWS_REGION="+region,
		"AWS_DEFAULT_REGION="+region,
		"AWS_CONFIG_FILE="+os.DevNull,
		"AWS_SHARED_CREDENTIALS_FILE="+os.DevNull,
		"AWS_PAGER=",
		"AWS_EC2_METADATA_DISABLED=true",
	)
}

// classifyStderr maps aws's last error line to the agent error codes.
func classifyStderr(stderr string, runErr error) error {
	msg := lastLine(stderr)
	if msg == "" {
		msg = runErr.Error()
	}
	code := cliutil.CodeError
	switch {
	case containsAny(msg, "AccessDenied", "UnauthorizedOperation", "UnrecognizedClient", "InvalidClientTokenId",
		"ExpiredToken", "AuthFailure", "SignatureDoesNotMatch", "Unable to locate credentials"):
		code = cliutil.CodeAuth
	case containsAny(msg, "NotFound", "NoSuch", "does not exist"):
		code = cliutil.CodeNotFound
	case containsAny(msg, "Throttl", "LimitExceeded", "RequestLimitExceeded"):
		code = cliutil.CodeQuota
	case containsAny(msg, "Could not connect", "Connect timeout", "Read timeout", "EndpointConnectionError"):
		code = cliutil.CodeNetwork
	case containsAny(msg, "Unknown options", "usage:", "Invalid choice", "Invalid value", "ValidationError",
		"ValidationException", "InvalidParameter", "InvalidFilter", "required"):
		code = cliutil.CodeInvalidArgument
	}
	return &cliutil.CodedError{Code: code, Message: msg}
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			return l
		}
	}
	return ""
}

func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}
