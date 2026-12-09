// @author Seok Kyun. Choi.
// @since 2026-07-03
package wiki

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/mdparse"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/registry"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <md-file>",
		Short: "두레이 위키 페이지를 수정한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}

			mdFile := args[0]
			id, _ := cmd.Flags().GetString("id")

			regPath, err := cliutil.RegistryPath(cmd.Flags(), cfg)
			if err != nil {
				return err
			}
			reg, err := registry.Load(regPath)
			if err != nil {
				return err
			}

			if id == "" {
				entry := reg.FindWiki(project, mdFile)
				if entry == nil {
					return fmt.Errorf("--id 플래그가 없고 %s 에 등록 정보가 없습니다", regPath)
				}
				id = entry.PageID
			}

			subjectFlag, _ := cmd.Flags().GetString("subject")
			subject, body, err := mdparse.ParseWithSubject(mdFile, subjectFlag)
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}
			if info.WikiID == "" {
				return fmt.Errorf("프로젝트 %q에 위키가 없습니다", project)
			}
			wikiID := info.WikiID

			referrers, given, err := referrersFromFlags(cmd.Flags(), client)
			if err != nil {
				return err
			}

			if err := client.UpdateWikiPage(wikiID, id, subject, body); err != nil {
				return err
			}
			if given {
				if err := client.SetWikiPageReferrers(wikiID, id, referrers); err != nil {
					return err
				}
			}

			result := pageResult{PageID: id, Referrers: referrers}
			if cfg.Dooray.Web != "" {
				result.URL = cfg.Dooray.Web + "/wiki/" + wikiID + "/" + id
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("id", "", "위키 페이지 ID (생략 시 레지스트리에서 자동 조회)")
	cmd.Flags().StringSlice("referrer", nil, referrerUsage+" — 주면 참조자 목록을 통째로 바꾸고, 생략하면 기존 참조자를 그대로 둔다")

	cmd.Flags().String("subject", "", subjectUsage)
	return cmd
}
