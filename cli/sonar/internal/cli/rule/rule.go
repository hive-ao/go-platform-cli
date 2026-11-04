// @author Seok Kyun. Choi.
// @since 2026-10-10
package rule

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/cliutil"
)

// NewCommand returns the `rule` command with its view subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "rule", Short: "SonarQube 규칙을 조회한다"}
	cmd.AddCommand(newViewCmd())
	return cmd
}

// viewResult is the human/JSON/YAML view of `rule view`. The human view is
// plain text (String) because the description is multi-line.
type viewResult struct {
	*sonarqube.Rule
}

// String implements fmt.Stringer for the human format.
func (r viewResult) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — %s\n", r.Key, r.Name)
	fmt.Fprintf(&b, "심각도: %s  유형: %s  언어: %s\n", r.Severity, r.Type, r.Language)
	if r.Description != "" {
		fmt.Fprintf(&b, "\n%s\n", r.Description)
	}
	if r.HowToFix != "" {
		fmt.Fprintf(&b, "\n고치는 법:\n%s\n", r.HowToFix)
	}
	return strings.TrimRight(b.String(), "\n")
}

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <ruleKey>",
		Short: "규칙의 이름·설명·심각도·고치는 법을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *sonarqube.Client) (any, *cliutil.Meta, error) {
				r, err := c.GetRule(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return viewResult{r}, nil, nil
			})
		},
	}
}
