// @author Seok Kyun. Choi.
// @since 2026-12-23
package meet

import (
	"context"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `meet` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "meet", Short: "구글 미트 — 회의 만들기·지난 회의 기록"}
	record := &cobra.Command{Use: "record", Short: "지난 회의 기록"}
	record.AddCommand(newRecordList(), newRecordView(), newParticipants())
	cmd.AddCommand(newCreate(), newView(), record)
	return cmd
}

func spaceView(s *google.MeetSpace) any {
	return cliutil.View(s, "NAME", s.Name, "URI", s.MeetingURI, "CODE", s.MeetingCode, "ACCESS", s.Config.AccessType)
}

func newCreate() *cobra.Command {
	var access string
	cmd := &cobra.Command{
		Use: "create", Short: "회의를 만든다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			a := strings.ToUpper(access)
			switch a {
			case "", "TRUSTED", "RESTRICTED":
			case "OPEN":
				if err := cliutil.Guard(cmd, "링크를 아는 누구나 승인 없이 들어온다", "--open"); err != nil {
					return err
				}
			default:
				return cliutil.Args("--access는 open·trusted·restricted 중 하나입니다: %q", access)
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				s, err := c.CreateMeetSpace(ctx, a)
				if err != nil {
					return nil, nil, err
				}
				return spaceView(s), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&access, "access", "", "들어올 수 있는 사람: trusted | restricted | open(허용 목록 필요). 비우면 계정 기본값")
	return cmd
}

func resource(prefix, s string) error {
	if _, err := google.ResourceName(prefix, s); err != nil {
		return &cliutil.ArgError{Err: err}
	}
	return nil
}

func newView() *cobra.Command {
	return &cobra.Command{
		Use: "view <spaces/ID|회의 코드>", Short: "회의 공간 하나", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := resource("spaces", args[0]); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				s, err := c.GetMeetSpace(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return spaceView(s), nil, nil
			})
		},
	}
}

func newRecordList() *cobra.Command {
	var filter, page string
	var max int
	cmd := &cobra.Command{
		Use: "list", Short: "회의 기록 (새것부터)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListConferenceRecords(ctx, filter, max, page)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Records))
				for i, r := range l.Records {
					rows[i] = []string{r.Name, r.StartTime, r.EndTime, r.Space}
				}
				return cliutil.ListPage("conferenceRecords", l.Records, l.NextPageToken, []string{"NAME", "START", "END", "SPACE"}, rows),
					&cliutil.Meta{Total: len(l.Records), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	cmd.Flags().StringVar(&filter, "filter", "", `거르기 (예: "start_time>=\"2026-12-01T00:00:00Z\"", "space.meeting_code=\"abc-mnop-xyz\"")`)
	cmd.Flags().IntVar(&max, "max", 25, "가져올 최대 개수")
	cmd.Flags().StringVar(&page, "page-token", "", "다음 쪽 토큰")
	return cmd
}

func newRecordView() *cobra.Command {
	return &cobra.Command{
		Use: "view <conferenceRecords/ID>", Short: "회의 기록 하나", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := resource("conferenceRecords", args[0]); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				r, err := c.GetConferenceRecord(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(r, "NAME", r.Name, "START", r.StartTime, "END", r.EndTime, "SPACE", r.Space, "EXPIRES", r.ExpireTime), nil, nil
			})
		},
	}
}

func who(p google.MeetParticipant) (string, string) {
	switch {
	case p.Signed != nil:
		return p.Signed.DisplayName, "signed_in"
	case p.Anonymous != nil:
		return p.Anonymous.DisplayName, "anonymous"
	case p.Phone != nil:
		return p.Phone.DisplayName, "phone"
	}
	return "", ""
}

func newParticipants() *cobra.Command {
	var page string
	var max int
	cmd := &cobra.Command{
		Use: "participants <conferenceRecords/ID>", Short: "회의 참가자", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := resource("conferenceRecords", args[0]); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListMeetParticipants(ctx, args[0], max, page)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Participants))
				for i, p := range l.Participants {
					n, kind := who(p)
					rows[i] = []string{n, kind, p.Start, p.End}
				}
				return cliutil.ListPage("participants", l.Participants, l.NextPageToken, []string{"NAME", "KIND", "JOINED", "LEFT"}, rows),
					&cliutil.Meta{Total: len(l.Participants), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	cmd.Flags().IntVar(&max, "max", 100, "가져올 최대 개수")
	cmd.Flags().StringVar(&page, "page-token", "", "다음 쪽 토큰")
	return cmd
}
