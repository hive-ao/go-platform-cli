// @author Seok Kyun. Choi.
// @since 2026-12-23
package contacts

import (
	"context"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `contacts` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "contacts", Short: "구글 연락처 — 찾기·보기·더하기·고치기"}
	cmd.AddCommand(newList(), newSearch(), newView(), newCreate(), newUpdate())
	return cmd
}

func name(c google.Contact) string {
	if len(c.Names) == 0 {
		return ""
	}
	return c.Names[0].DisplayName
}

func joined(v []google.ContactValue) string {
	s := make([]string, len(v))
	for i, x := range v {
		s[i] = x.Value
	}
	return strings.Join(s, ", ")
}

func rows(list []google.Contact) [][]string {
	out := make([][]string, len(list))
	for i, c := range list {
		out[i] = []string{c.ResourceName, cliutil.Cell(name(c), 30), cliutil.Cell(joined(c.Emails), 50), cliutil.Cell(joined(c.Phones), 40)}
	}
	return out
}

var head = []string{"ID", "NAME", "EMAIL", "PHONE"}

func contactView(c *google.Contact) any {
	org := ""
	if len(c.Organizations) > 0 {
		org = strings.TrimSpace(c.Organizations[0].Name + " " + c.Organizations[0].Title)
	}
	return cliutil.View(c, "ID", c.ResourceName, "NAME", name(*c), "EMAIL", joined(c.Emails), "PHONE", joined(c.Phones), "ORG", org, "NOTE", joined(c.Biographies))
}

func newList() *cobra.Command {
	var page string
	var max int
	cmd := &cobra.Command{
		Use: "list", Short: "연락처 목록", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListContacts(ctx, max, page)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListPage("contacts", l.Contacts, l.NextPageToken, head, rows(l.Contacts)),
					&cliutil.Meta{Total: len(l.Contacts), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	cmd.Flags().IntVar(&max, "max", 25, "가져올 최대 개수")
	cmd.Flags().StringVar(&page, "page-token", "", "다음 쪽 토큰")
	return cmd
}

func newSearch() *cobra.Command {
	var max int
	cmd := &cobra.Command{
		Use: "search <검색어>", Short: "이름·메일·전화의 앞부분으로 찾는다 (최대 30)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(args[0]) == "" {
				return cliutil.Args("검색어가 비었습니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.SearchContacts(ctx, args[0], max)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.List("contacts", l, head, rows(l)), &cliutil.Meta{Total: len(l)}, nil
			})
		},
	}
	cmd.Flags().IntVar(&max, "max", 10, "가져올 최대 개수 (30 이하)")
	return cmd
}

func newView() *cobra.Command {
	return &cobra.Command{
		Use: "view <people/ID>", Short: "연락처 하나", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := google.ContactResource(args[0]); err != nil {
				return &cliutil.ArgError{Err: err}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				x, err := c.GetContact(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return contactView(x), nil, nil
			})
		},
	}
}

func inputFlags(cmd *cobra.Command, in *google.ContactInput) {
	f := cmd.Flags()
	f.StringVar(&in.GivenName, "given-name", "", "이름")
	f.StringVar(&in.FamilyName, "family-name", "", "성")
	f.StringArrayVar(&in.Emails, "email", nil, "메일 (반복 가능)")
	f.StringArrayVar(&in.Phones, "phone", nil, "전화 (반복 가능)")
	f.StringVar(&in.Organization, "org", "", "회사")
	f.StringVar(&in.Title, "title", "", "직함")
	f.StringVar(&in.Note, "note", "", "메모")
}

func empty(in google.ContactInput) bool {
	return in.GivenName == "" && in.FamilyName == "" && len(in.Emails) == 0 && len(in.Phones) == 0 &&
		in.Organization == "" && in.Title == "" && in.Note == ""
}

func newCreate() *cobra.Command {
	var in google.ContactInput
	cmd := &cobra.Command{
		Use: "create", Short: "연락처를 더한다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if empty(in) {
				return cliutil.Args("--given-name, --email, --phone 같은 칸이 하나는 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				x, err := c.CreateContact(ctx, in)
				if err != nil {
					return nil, nil, err
				}
				return contactView(x), nil, nil
			})
		},
	}
	inputFlags(cmd, &in)
	return cmd
}

func newUpdate() *cobra.Command {
	var in google.ContactInput
	cmd := &cobra.Command{
		Use: "update <people/ID>", Short: "준 칸만 고친다 (--email·--phone은 그 칸의 값 전부를 바꾼다)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := google.ContactResource(args[0]); err != nil {
				return &cliutil.ArgError{Err: err}
			}
			if empty(in) {
				return cliutil.Args("고칠 칸을 하나는 주세요")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				x, err := c.UpdateContact(ctx, args[0], in)
				if err != nil {
					return nil, nil, err
				}
				return contactView(x), nil, nil
			})
		},
	}
	inputFlags(cmd, &in)
	return cmd
}
