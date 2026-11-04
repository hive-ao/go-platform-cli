// @author Seok Kyun. Choi.
// @since 2026-10-09
package ec2

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// NewCommand returns the `ec2` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "ec2", Short: "EC2 인스턴스를 조회한다"}
	cmd.AddCommand(newListCmd())
	return cmd
}

type listResult struct {
	Instances []awscli.EC2Instance `json:"instances"`
}

// Header implements output.Tabler.
func (r listResult) Header() []string {
	return []string{"ID", "NAME", "STATE", "TYPE", "ZONE", "PRIVATE_IP", "PUBLIC_IP", "LAUNCHED"}
}

// Rows implements output.Tabler.
func (r listResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Instances))
	for _, i := range r.Instances {
		rows = append(rows, []string{i.ID, i.Name, i.State, i.Type, i.Zone, i.PrivateIP, i.PublicIP, cliutil.Time(i.LaunchTime)})
	}
	return rows
}

// ParseTags turns repeated "k=v" flags into a map; a bad entry is an ArgError.
func ParseTags(tags []string) (map[string]string, error) {
	if len(tags) == 0 {
		return nil, nil
	}
	m := make(map[string]string, len(tags))
	for _, t := range tags {
		k, v, ok := strings.Cut(t, "=")
		if !ok || k == "" {
			return nil, &cliutil.ArgError{Err: fmt.Errorf("--tag는 key=value 형식이어야 한다: %q", t)}
		}
		m[k] = v
	}
	return m, nil
}

func newListCmd() *cobra.Command {
	var states, tags []string
	var limit int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "인스턴스 목록 (기본 50건, 최대 500)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			tagMap, err := ParseTags(tags)
			if err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				list, err := c.ListEC2Instances(ctx, awscli.EC2Options{States: states, Tags: tagMap, Limit: limit})
				if err != nil {
					return nil, nil, err
				}
				if list == nil {
					list = []awscli.EC2Instance{}
				}
				return listResult{list}, &cliutil.Meta{Total: len(list)}, nil
			})
		},
	}
	cmd.Flags().StringSliceVar(&states, "state", nil, "인스턴스 상태 필터 (running,stopped … 쉼표 구분)")
	cmd.Flags().StringArrayVar(&tags, "tag", nil, "태그 필터 key=value (반복 가능, AND)")
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 건수 (기본 50, 최대 500)")
	return cmd
}
