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

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <md-file>",
		Short: "두레이 위키 페이지를 등록한다",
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

			parent, _ := cmd.Flags().GetString("parent")
			mdFile := args[0]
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

			if parent == "" {
				parent, err = cliutil.ResolveWikiHomePage(cmd.Flags(), cfg, client, project, wikiID)
				if err != nil {
					return err
				}
			}

			referrers, _, err := referrersFromFlags(cmd.Flags(), client)
			if err != nil {
				return err
			}

			pageID, err := client.CreateWikiPage(wikiID, parent, subject, body, referrers...)
			if err != nil {
				return err
			}

			regPath, err := cliutil.RegistryPath(cmd.Flags(), cfg)
			if err != nil {
				return err
			}
			reg, err := registry.Load(regPath)
			if err != nil {
				return err
			}
			reg.SetWiki(project, mdFile, wikiID, pageID)
			if err := reg.Save(regPath); err != nil {
				return err
			}

			result := pageResult{PageID: pageID, Referrers: referrers}
			if cfg.Dooray.Web != "" {
				result.URL = cfg.Dooray.Web + "/wiki/" + wikiID + "/" + pageID
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("parent", "", "상위 페이지 ID (생략 시 루트에 생성)")
	cmd.Flags().StringSlice("referrer", nil, referrerUsage)

	cmd.Flags().String("subject", "", subjectUsage)
	return cmd
}
