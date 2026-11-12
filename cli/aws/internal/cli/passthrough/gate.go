// @author Seok Kyun. Choi.
// @since 2026-11-12
package passthrough

import (
	"strings"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// BinName is the name allow.yaml uses for this CLI.
const BinName = "aws-ro-cli"

// readPrefixes are the operation name prefixes forwarded to aws without asking.
var readPrefixes = []string{"describe-", "list-", "get-"}

// readOps are read operations that do not follow readPrefixes ("service op").
var readOps = map[string]bool{
	"logs filter-log-events": true,
	"logs tail":              true,
	"s3 ls":                  true,
}

// exposedPrefixes name operations that return a secret value or mint
// credentials ("service op-prefix"). They stay closed even when allow.yaml
// lists them.
var exposedPrefixes = []string{
	"secretsmanager get-secret-value",
	"secretsmanager batch-get-secret-value",
	"kms decrypt",
	"kms generate-data-key",
	"sts assume-role",
	"sts get-session-token",
	"sts get-federation-token",
	"ecr get-login-password",
	"ecr get-authorization-token",
	"ecr-public get-authorization-token",
	"codeartifact get-authorization-token",
	"eks get-token",
	"rds generate-db-auth-token",
	"s3api get-object",
	"s3 presign",
	"sso get-role-credentials",
	"cognito-identity get-credentials-for-identity",
	"redshift get-cluster-credentials",
	"redshift-serverless get-credentials",
	"lightsail get-instance-access-details",
	"lightsail get-relational-database-master-user-password",
	"glue get-connection",
	"lambda get-function",
	"ec2 get-password-data",
	"ec2 describe-launch-template-versions",
	"autoscaling describe-launch-configurations",
	"ec2 get-launch-template-data",
	"ec2 describe-spot-fleet-requests",
	"ec2 describe-spot-instance-requests",
}

// valueFlagOps return secret values only with the flag ("service op" → flags).
var valueFlagOps = map[string][]string{
	"apigateway get-api-key":  {"--include-value", "--include-values"},
	"apigateway get-api-keys": {"--include-value", "--include-values"},
}

// valueFlagValues return secret values only when a flag carries one of the
// listed values ("service op" → flag → values, compared case-insensitively).
var valueFlagValues = map[string]map[string][]string{
	"ec2 describe-instance-attribute": {"--attribute": {"userData"}},
}

// flagValues returns the values given to the flag name, in "--f v" and
// "--f=v" form; a prefix abbreviation of the name counts as the flag.
func flagValues(args []string, name string) []string {
	var out []string
	for i, a := range args {
		if a == "--" {
			break
		}
		n := flagName(a)
		if !strings.HasPrefix(n, "--") || len(n) <= 2 || !strings.HasPrefix(name, n) {
			continue
		}
		if _, v, ok := strings.Cut(a, "="); ok {
			out = append(out, v)
		} else if i+1 < len(args) {
			out = append(out, args[i+1])
		}
	}
	return out
}

// ssmValueOps return a parameter value; --with-decryption makes that value
// plain text.
var ssmValueOps = map[string]bool{
	"get-parameter":          true,
	"get-parameters":         true,
	"get-parameters-by-path": true,
	"get-parameter-history":  true,
}

// blockedFlags are aws global flags that are never forwarded. --endpoint-url
// sends the signed request (and so the key) to another host; --ca-bundle and
// --no-verify-ssl weaken the TLS check that protects it.
// --cli-input-json·--cli-input-yaml could carry a value-exposing parameter
// past the checks below.
var blockedFlags = []string{"--endpoint-url", "--ca-bundle", "--no-verify-ssl", "--cli-input-json", "--cli-input-yaml"}

// flagName returns the flag name of a token such as "--region=x" ("--region").
func flagName(tok string) string {
	if i := strings.IndexByte(tok, '='); i >= 0 {
		return tok[:i]
	}
	return tok
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		// aws의 인자 해석기는 모호하지 않은 접두 줄임(--endpoint)도 받으므로
		// 이름의 접두인 토큰도 그 플래그로 본다.
		if n := flagName(a); strings.HasPrefix(n, "--") && len(n) > 2 && strings.HasPrefix(name, n) {
			return true
		}
	}
	return false
}

func exposedReason(service, op string, args []string) string {
	for _, e := range exposedPrefixes {
		s, p, _ := strings.Cut(e, " ")
		if s == service && strings.HasPrefix(op, p) {
			return "값·자격증명을 내보내는 작업이라 allow.yaml로도 열 수 없습니다"
		}
	}
	if service == "ssm" && ssmValueOps[op] {
		if hasFlag(args, "--with-decryption") {
			return "SSM 파라미터 값을 복호화해 내보내는 호출이라 allow.yaml로도 열 수 없습니다(--with-decryption)"
		}
	}
	for _, f := range valueFlagOps[service+" "+op] {
		if hasFlag(args, f) {
			return "키 값을 내보내는 호출이라 allow.yaml로도 열 수 없습니다(" + f + ")"
		}
	}
	for f, vals := range valueFlagValues[service+" "+op] {
		for _, got := range flagValues(args, f) {
			// aws가 값을 file://·http(s)://에서 읽어 오므로 검사할 수 없는 값은 막는다.
			lg := strings.ToLower(got)
			for _, pre := range []string{"file://", "fileb://", "http://", "https://"} {
				if strings.HasPrefix(lg, pre) {
					return "값을 파일·URL에서 읽는 호출은 검사할 수 없어 allow.yaml로도 열 수 없습니다(" + f + ")"
				}
			}
			for _, v := range vals {
				if strings.EqualFold(got, v) {
					return "값을 내보내는 호출이라 allow.yaml로도 열 수 없습니다(" + f + " " + v + ")"
				}
			}
		}
	}
	return ""
}

func isReadOp(service, op string) bool {
	if readOps[service+" "+op] {
		return true
	}
	for _, p := range readPrefixes {
		if strings.HasPrefix(op, p) {
			return true
		}
	}
	return false
}

// Check decides whether "<service> <op>" with the forwarded args may reach the
// official aws CLI. It returns nil to forward, a *cliutil.CodedError
// (not_allowed) for what stays closed, or the guard's error when allow.yaml
// does not list a non-read operation.
func Check(service, op string, args []string) error {
	for _, f := range blockedFlags {
		if hasFlag(args, f) {
			return &cliutil.CodedError{Code: cliutil.CodeNotAllowed, Message: BinName + "는 aws의 " + f + "를 넘기지 않습니다 — 자격증명이 다른 호스트·약한 TLS로 나갈 수 있습니다"}
		}
	}
	if r := exposedReason(service, op, args); r != "" {
		return &cliutil.CodedError{Code: cliutil.CodeNotAllowed, Message: BinName + " " + service + " " + op + ": " + r}
	}
	if isReadOp(service, op) {
		return nil
	}
	return guard.Check(BinName, service+" "+op, "읽기 전용이 아닌 작업(허용 목록에 없는 aws 작업)")
}
