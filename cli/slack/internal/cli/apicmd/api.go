// Package apicmd is the raw escape hatch to the Slack Web API. Read methods go
// through; every other method needs "api <method>" in the allow file; delete*
// methods are never sent (the SDK refuses them).
package apicmd

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// policy gates by method name: IsRead names pass, the rest need the allow file.
var policy = rawapi.Policy{Bin: "slack-cli"}

// readLast are the last segments that mark a read method (conversations.history …).
var readLast = map[string]bool{"list": true, "info": true, "history": true, "replies": true, "members": true}

// methodRe is the only shape of method name the command sends or classifies:
// dot-separated words of letters, digits and underscores.
var methodRe = regexp.MustCompile(`^[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)+$`)

// ValidName reports whether name is a well-formed Slack method name.
func ValidName(name string) bool { return methodRe.MatchString(name) }

// IsRead reports whether a Slack API method only reads: auth.test,
// users.lookupByEmail, users.getPresence, users.profile.get, search.* and any
// method whose last segment is list·info·history·replies·members.
func IsRead(name string) bool {
	if !ValidName(name) {
		return false
	}
	switch name {
	case "auth.test", "users.lookupByEmail", "users.getPresence", "users.profile.get":
		return true
	}
	if strings.HasPrefix(name, "search.") {
		return true
	}
	last := name[strings.LastIndex(name, ".")+1:]
	return strings.Contains(name, ".") && readLast[last]
}

// NewCommand returns the `api` command.
func NewCommand() *cobra.Command {
	var fields []string
	cmd := &cobra.Command{
		Use:   "api <API 메서드>",
		Short: "Slack Web API 메서드를 직접 부른다 (조회 메서드 그대로, 그 밖은 허용 목록)",
		Long: `Slack Web API 메서드를 이름으로 부르고 응답 JSON을 그대로 돌려준다(--agent면 data에).
예: slack-cli api conversations.history -f channel=C123 -f limit=5
-f key=value는 메서드 매개변수다. 조회 메서드(auth.test, search.*, 마지막 마디가 list·info·history·replies·members인 것,
users.lookupByEmail·users.getPresence·users.profile.get)는 그대로 보낸다. 그 밖의 메서드(chat.postMessage 등)는
~/.config/hive-cli/allow.yaml의 slack-cli에 "api chat.postMessage"처럼 사람이 적어 둔 것만 보낸다. delete* 메서드는 열 수 없다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if !ValidName(name) {
				return fmt.Errorf("Slack 메서드 이름 형식이 아닙니다(예: conversations.history): %q", name)
			}
			if err := policy.CheckName(name, IsRead); err != nil {
				return err
			}
			params, err := parseFields(fields)
			if err != nil {
				return err
			}
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			raw, err := client.Call(cmd.Context(), name, params)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, rawapi.Data(raw), nil)
		},
	}
	cmd.Flags().StringArrayVarP(&fields, "field", "f", nil, "메서드 매개변수 key=value (반복 가능)")
	return cmd
}

func parseFields(fields []string) (url.Values, error) {
	v := url.Values{}
	for _, f := range fields {
		k, val, ok := strings.Cut(f, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("-f는 key=value 형식이어야 합니다: %q", f)
		}
		v.Add(k, val)
	}
	return v, nil
}
