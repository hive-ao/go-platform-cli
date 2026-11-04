// @author Seok Kyun. Choi.
// @since 2026-10-09
package dns

import (
	"errors"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/cloudflare"
)

// NewCommand returns the `dns` command with list and create subcommands.
// There is no update or delete: changing existing records can alter live traffic.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "dns", Short: "DNS 레코드를 조회하거나 추가한다 (수정·삭제는 없다)"}
	cmd.AddCommand(newListCmd(), newCreateCmd())
	return cmd
}

var head = []string{"ID", "TYPE", "NAME", "CONTENT", "TTL", "PROXIED"}

func row(r cloudflare.DNSRecord) []string {
	ttl := strconv.Itoa(r.TTL)
	if r.TTL == 1 {
		ttl = "auto"
	}
	return []string{r.ID, r.Type, r.Name, r.Content, ttl, strconv.FormatBool(r.Proxied)}
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <zone>",
		Short: "존의 DNS 레코드를 조회한다 (존 ID 또는 도메인 이름)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			typ, _ := cmd.Flags().GetString("type")
			name, _ := cmd.Flags().GetString("name")
			limit, _ := cmd.Flags().GetInt("limit")
			recs, err := client.ListDNSRecords(ctx, args[0], cloudflare.DNSRecordsOptions{Type: typ, Name: name, Limit: limit})
			if err != nil {
				return err
			}
			res := cliutil.List[cloudflare.DNSRecord]{Key: "records", Items: recs, Head: head, Row: row}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, res.Meta())
		},
	}
	cmd.Flags().String("type", "", "레코드 타입 (A, AAAA, CNAME, TXT ...)")
	cmd.Flags().String("name", "", "레코드 이름 (www, @, 전체 이름)")
	cmd.Flags().Int("limit", 50, "최대 건수 (최대 500)")
	return cmd
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <zone> --type T --name N --content C [--ttl S] [--proxied]",
		Short: "DNS 레코드를 추가한다 — 같은 타입·이름이 이미 있으면 만들지 않고 오류",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			typ, _ := cmd.Flags().GetString("type")
			name, _ := cmd.Flags().GetString("name")
			content, _ := cmd.Flags().GetString("content")
			if typ == "" || name == "" || content == "" {
				return &cliutil.ArgError{Err: errors.New("--type, --name, --content는 필수입니다")}
			}
			ttl, _ := cmd.Flags().GetInt("ttl")
			proxied, _ := cmd.Flags().GetBool("proxied")
			comment, _ := cmd.Flags().GetString("comment")

			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			rec, err := client.CreateDNSRecord(ctx, args[0], cloudflare.CreateDNSRecordInput{
				Type: typ, Name: name, Content: content, TTL: ttl, Proxied: proxied, Comment: comment,
			})
			if err != nil {
				return err
			}
			res := cliutil.List[cloudflare.DNSRecord]{Key: "record", Items: []cloudflare.DNSRecord{*rec}, Head: head, Row: row}
			if cfg.Agent.Enabled || cfg.Output.Format != "human" {
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, *rec, nil)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, nil)
		},
	}
	cmd.Flags().String("type", "", "레코드 타입 (필수)")
	cmd.Flags().String("name", "", "레코드 이름 (필수; www, @, 전체 이름)")
	cmd.Flags().String("content", "", "레코드 값 (필수)")
	cmd.Flags().Int("ttl", 0, "TTL 초 (0 또는 1이면 자동)")
	cmd.Flags().Bool("proxied", false, "Cloudflare 프록시 경유 (A, AAAA, CNAME)")
	cmd.Flags().String("comment", "", "레코드 메모")
	return cmd
}
