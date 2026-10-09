// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-aws-cli/internal/output"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// DefaultTimeout bounds one command's AWS calls.
const DefaultTimeout = 30 * time.Second

// Meta carries list info for agent-mode responses.
type Meta struct {
	Total int `json:"total,omitempty"`
}

type successEnvelope struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
	Meta   *Meta  `json:"meta,omitempty"`
}

// AddGlobalFlags registers the persistent flags every command shares.
func AddGlobalFlags(fs *pflag.FlagSet) {
	fs.String("profile", "", "AWS 공유 설정의 프로필 (비면 AWS_PROFILE, 없으면 기본 자격증명 체인)")
	fs.String("region", "", "AWS 리전 (비면 AWS_REGION, 프로필 설정)")
	fs.Duration("timeout", DefaultTimeout, "명령 하나의 제한 시간")
	fs.Bool("json", false, "JSON 형식으로 출력")
	fs.Bool("yaml", false, "YAML 형식으로 출력")
	fs.Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력)")
}

// ResolveAgentMode reports whether agent mode is on: --agent, else the
// AWS_RO_CLI_AGENT_MODE environment variable. Used once before Cobra
// dispatches so a failing command still prints the matching error format.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("aws-ro-cli-agent-detect", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	fs.Bool("agent", false, "")
	_ = fs.Parse(args)
	if agent, _ := fs.GetBool("agent"); agent {
		return true
	}
	return agentFromEnv()
}

func agentFromEnv() bool {
	switch strings.ToLower(os.Getenv("AWS_RO_CLI_AGENT_MODE")) {
	case "1", "true", "yes":
		return true
	}
	return false
}

// Run builds the SDK client from the global flags, runs fn under the
// command timeout and writes its result. fn returns the data (a
// output.Tabler for human tables) and optional meta.
func Run(cmd *cobra.Command, fn func(ctx context.Context, c *awscli.Client) (any, *Meta, error)) error {
	fl := cmd.Flags()
	profile, _ := fl.GetString("profile")
	region, _ := fl.GetString("region")
	timeout, _ := fl.GetDuration("timeout")
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
	defer cancel()

	client, err := awscli.New(ctx, awscli.Options{Profile: profile, Region: region})
	if err != nil {
		return err
	}
	data, meta, err := fn(ctx, client)
	if err != nil {
		return err
	}
	return WriteResult(cmd, data, meta)
}

// WriteResult renders data per the output flags: agent mode wraps it in the
// {"status":"success",...} envelope; otherwise --json, --yaml or a table.
func WriteResult(cmd *cobra.Command, data any, meta *Meta) error {
	w := cmd.OutOrStdout()
	fl := cmd.Flags()
	agent, _ := fl.GetBool("agent")
	if agent || agentFromEnv() {
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(successEnvelope{Status: "success", Data: data, Meta: meta})
	}
	if j, _ := fl.GetBool("json"); j {
		return output.Write(w, output.FormatJSON, data)
	}
	if y, _ := fl.GetBool("yaml"); y {
		return output.Write(w, output.FormatYAML, data)
	}
	return output.Write(w, output.FormatHuman, data)
}

// Time formats t for table cells.
func Time(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
