// @author Seok Kyun. Choi.
// @since 2026-10-26
package ecr

import (
	"context"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// NewCommand returns the `ecr` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "ecr", Short: "ECR 리포지토리·이미지·정책을 조회한다"}
	cmd.AddCommand(newReposCmd(), newImagesCmd(), newPolicyCmd())
	return cmd
}

type reposResult struct {
	Repositories []awscli.ECRRepository `json:"repositories"`
}

// Header implements output.Tabler.
func (r reposResult) Header() []string {
	return []string{"NAME", "FOUND", "URI", "CREATED", "TAG_MUTABILITY", "SCAN_ON_PUSH"}
}

// Rows implements output.Tabler. A missing repository has only its name and FOUND=false.
func (r reposResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Repositories))
	for _, repo := range r.Repositories {
		created := ""
		if repo.CreatedAt != nil {
			created = cliutil.Time(*repo.CreatedAt)
		}
		rows = append(rows, []string{repo.Name, strconv.FormatBool(repo.Found), repo.URI, created, repo.TagMutability, strconv.FormatBool(repo.ScanOnPush)})
	}
	return rows
}

func newReposCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "repos <name>...",
		Short: "이름으로 리포지토리 조회 — 없는 리포는 found=false로 표시",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				list, err := c.GetECRRepositories(ctx, args)
				if err != nil {
					return nil, nil, err
				}
				return reposResult{list}, &cliutil.Meta{Total: len(list)}, nil
			})
		},
	}
}

type imagesResult struct {
	Images []awscli.ECRImage `json:"images"`
}

// Header implements output.Tabler.
func (r imagesResult) Header() []string {
	return []string{"PUSHED", "TAGS", "DIGEST", "SIZE_BYTES"}
}

// Rows implements output.Tabler.
func (r imagesResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Images))
	for _, img := range r.Images {
		pushed := ""
		if img.PushedAt != nil {
			pushed = cliutil.Time(*img.PushedAt)
		}
		rows = append(rows, []string{pushed, strings.Join(img.Tags, ","), img.Digest, strconv.FormatInt(img.SizeBytes, 10)})
	}
	return rows
}

func newImagesCmd() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "images <repo>",
		Short: "리포지토리의 이미지 — 태그·digest·push 시각 (최신 순)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				list, err := c.ListECRImages(ctx, args[0], "", limit)
				if err != nil {
					return nil, nil, err
				}
				if list == nil {
					list = []awscli.ECRImage{}
				}
				return imagesResult{list}, &cliutil.Meta{Total: len(list)}, nil
			})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 건수 (기본 20, 최대 1000)")
	return cmd
}

// Policy statuses of one `ecr policy` row.
const (
	statusPolicy       = "policy"
	statusNoPolicy     = "no_policy"
	statusNoRepository = "no_repository"
)

// policyRow is one repository's policy lookup. Text is the policy JSON exactly as ECR returned it.
type policyRow struct {
	Repository string `json:"repository"`
	RegistryID string `json:"registryId,omitempty"`
	Status     string `json:"status"`
	Found      bool   `json:"found"`
	Text       string `json:"text,omitempty"`
}

type policyResult struct {
	Policies []policyRow `json:"policies"`
}

// Header implements output.Tabler.
func (r policyResult) Header() []string {
	return []string{"REPOSITORY", "STATUS", "POLICY"}
}

// Rows implements output.Tabler. The policy text is collapsed to one line; --agent keeps it verbatim.
func (r policyResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Policies))
	for _, p := range r.Policies {
		rows = append(rows, []string{p.Repository, p.Status, strings.Join(strings.Fields(p.Text), " ")})
	}
	return rows
}

// lookupPolicies reads each repository's policy in argument order. A missing repository becomes a
// no_repository row; any other error fails the whole call.
func lookupPolicies(ctx context.Context, c *awscli.Client, repos []string, registryID string) ([]policyRow, error) {
	rows := make([]policyRow, 0, len(repos))
	for _, repo := range repos {
		p, err := c.GetECRRepositoryPolicy(ctx, repo, registryID)
		switch {
		case err == nil && p.Found:
			rows = append(rows, policyRow{p.Repository, p.RegistryID, statusPolicy, true, p.Text})
		case err == nil:
			rows = append(rows, policyRow{Repository: repo, RegistryID: registryID, Status: statusNoPolicy})
		case awscli.IsNotFound(err):
			rows = append(rows, policyRow{Repository: repo, RegistryID: registryID, Status: statusNoRepository})
		default:
			return nil, err
		}
	}
	return rows, nil
}

func newPolicyCmd() *cobra.Command {
	var registryID string
	cmd := &cobra.Command{
		Use:   "policy <repo>...",
		Short: "리포지토리 정책 조회 — 정책 없음(no_policy)·리포 없음(no_repository)은 행으로 구분",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				rows, err := lookupPolicies(ctx, c, args, registryID)
				if err != nil {
					return nil, nil, err
				}
				return policyResult{rows}, &cliutil.Meta{Total: len(rows)}, nil
			})
		},
	}
	cmd.Flags().StringVar(&registryID, "registry-id", "", "리포가 속한 계정 ID (기본: 자격증명의 계정)")
	return cmd
}
