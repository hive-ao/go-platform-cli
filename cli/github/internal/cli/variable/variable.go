// @author Seok Kyun. Choi.
// @since 2026-10-24
package variable

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// NewCommand returns the `variable` command for repository-level Actions
// variables (organization and environment variables are out of scope).
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "variable",
		Short: "GitHub Actions 저장소 변수를 조회·설정·삭제한다",
	}

	cmd.AddCommand(newListCmd(), newGetCmd(), newSetCmd(), newDeleteCmd())

	return cmd
}

// variableResult is the human/JSON/YAML view of a single repository variable.
type variableResult struct {
	Name      string `json:"name" yaml:"name"`
	Value     string `json:"value" yaml:"value"`
	CreatedAt string `json:"created_at,omitempty" yaml:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty" yaml:"updated_at,omitempty"`
}

// String renders variableResult for human-mode output (used via fmt's %v).
func (r variableResult) String() string {
	return fmt.Sprintf("Name:    %s\nValue:   %s\nUpdated: %s", r.Name, r.Value, r.UpdatedAt)
}

func newVariableResult(v *github.ActionsVariable) variableResult {
	r := variableResult{Name: v.Name, Value: v.Value}
	if v.CreatedAt != nil {
		r.CreatedAt = v.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if v.UpdatedAt != nil {
		r.UpdatedAt = v.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	return r
}

// variableListResult implements output.Tabler for human-mode table rendering.
type variableListResult []variableResult

// Header implements output.Tabler.
func (l variableListResult) Header() []string {
	return []string{"NAME", "VALUE", "UPDATED"}
}

// Rows implements output.Tabler.
func (l variableListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, r.Value, r.UpdatedAt}
	}
	return rows
}

// variableSetResult reports whether set created a new variable or updated one.
type variableSetResult struct {
	Name    string `json:"name" yaml:"name"`
	Value   string `json:"value" yaml:"value"`
	Created bool   `json:"created" yaml:"created"`
}

// String renders variableSetResult for human-mode output (used via fmt's %v).
func (r variableSetResult) String() string {
	return fmt.Sprintf("Name:    %s\nValue:   %s\nCreated: %t", r.Name, r.Value, r.Created)
}

// variableDeleteResult returns the deleted value so `variable set` can restore it.
type variableDeleteResult struct {
	Name    string `json:"name" yaml:"name"`
	Value   string `json:"value" yaml:"value"`
	Deleted bool   `json:"deleted" yaml:"deleted"`
}

// String renders variableDeleteResult for human-mode output (used via fmt's %v).
func (r variableDeleteResult) String() string {
	return fmt.Sprintf("Name:    %s\nValue:   %s\nDeleted: %t", r.Name, r.Value, r.Deleted)
}

// validateName rejects empty names before any config or network work.
func validateName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("변수 이름이 비어 있습니다")
	}
	return s, nil
}

// isNotFound reports whether err is a GitHub 404 response.
func isNotFound(err error) bool {
	var er *github.ErrorResponse
	return errors.As(err, &er) && er.Response != nil && er.Response.StatusCode == http.StatusNotFound
}
