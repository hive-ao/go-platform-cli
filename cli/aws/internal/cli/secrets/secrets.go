// @author Seok Kyun. Choi.
// @since 2026-10-27
package secrets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// NewCommand returns the `secrets` command group. Only `get` reads a value.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "secrets", Short: "Secrets Manager 시크릿을 조회한다 (값은 get만 반환한다)"}
	cmd.AddCommand(newListCmd(), newGetCmd())
	return cmd
}

type listResult struct {
	Secrets []awscli.Secret `json:"secrets"`
}

// Header implements output.Tabler.
func (r listResult) Header() []string { return []string{"NAME", "DESCRIPTION", "LAST_CHANGED"} }

// Rows implements output.Tabler.
func (r listResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Secrets))
	for _, s := range r.Secrets {
		rows = append(rows, []string{s.Name, s.Description, cliutil.Time(s.LastChanged)})
	}
	return rows
}

func newListCmd() *cobra.Command {
	var prefix string
	var limit int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "시크릿 이름·설명·변경 시각 — 값 없음 (기본 50건, 최대 500)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				list, err := c.ListSecrets(ctx, awscli.SecretsOptions{Prefix: prefix, Limit: limit})
				if err != nil {
					return nil, nil, err
				}
				if list == nil {
					list = []awscli.Secret{}
				}
				return listResult{list}, &cliutil.Meta{Total: len(list)}, nil
			})
		},
	}
	cmd.Flags().StringVar(&prefix, "prefix", "", "시크릿 이름 접두사 (예: abfi/)")
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 건수 (기본 50, 최대 500)")
	return cmd
}

// valueResult is one secret's value. In the human format String() prints the
// bare value so the output can be piped.
type valueResult struct {
	Name      string `json:"name"`
	VersionID string `json:"version_id"`
	Key       string `json:"key,omitempty"`
	Value     string `json:"value"`
}

// String implements fmt.Stringer; output.Write prints it plus a newline.
func (r valueResult) String() string { return r.Value }

// extractKey returns the value of key in secretString, a JSON object. A string
// value is returned unquoted, anything else as compact JSON. Errors never
// contain the secret's content.
func extractKey(secretString, key string) (string, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(secretString), &obj); err != nil {
		return "", &cliutil.ArgError{Err: errors.New("시크릿 값이 JSON 객체가 아니라 --key를 쓸 수 없습니다")}
	}
	raw, ok := obj[key]
	if !ok {
		return "", &cliutil.ArgError{Err: errors.New("시크릿에 키 " + key + "가 없습니다")}
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s, nil
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return "", &cliutil.ArgError{Err: errors.New("키 " + key + "의 값을 읽을 수 없습니다")}
	}
	return buf.String(), nil
}

// buildValue turns a fetched secret into the command result.
func buildValue(v awscli.SecretValue, key string) (valueResult, error) {
	if v.Binary || v.SecretString == "" {
		return valueResult{}, &cliutil.ArgError{Err: errors.New("문자열 값이 없는 시크릿입니다 (바이너리 시크릿은 지원하지 않습니다)")}
	}
	res := valueResult{Name: v.Name, VersionID: v.VersionID, Value: v.SecretString}
	if key != "" {
		val, err := extractKey(v.SecretString, key)
		if err != nil {
			return valueResult{}, err
		}
		res.Key, res.Value = key, val
	}
	return res, nil
}

func newGetCmd() *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "get <secret-id>",
		Short: "시크릿 값을 읽는다 — 값만 출력, --key로 JSON 키 하나만",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				v, err := c.GetSecretValue(ctx, args[0], "")
				if err != nil {
					return nil, nil, err
				}
				res, err := buildValue(v, key)
				if err != nil {
					return nil, nil, err
				}
				return res, nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&key, "key", "", "SecretString(JSON 객체)에서 꺼낼 키")
	return cmd
}
