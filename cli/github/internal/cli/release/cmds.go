package release

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

type env struct {
	cfg         *config.Config
	client      *github.Client
	owner, repo string
}

func setup(cmd *cobra.Command) (*env, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, err
	}
	owner, repo, err := cliutil.RepoRef(cmd.Flags())
	if err != nil {
		return nil, err
	}
	client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
	if err != nil {
		return nil, err
	}
	return &env{cfg: cfg, client: client, owner: owner, repo: repo}, nil
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Release 목록을 조회한다(최신 먼저)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			e, err := setup(cmd)
			if err != nil {
				return err
			}
			limit, _ := cmd.Flags().GetInt("limit")
			if limit < 1 {
				return fmt.Errorf("--limit는 1 이상이어야 합니다")
			}
			opts := &github.ListOptions{PerPage: min(limit, 100)}
			out := releaseListResult{}
			for len(out) < limit {
				rs, resp, err := e.client.Repositories.ListReleases(cmd.Context(), e.owner, e.repo, opts)
				if err != nil {
					return err
				}
				for _, r := range rs {
					if len(out) == limit {
						break
					}
					out = append(out, newReleaseResult(r, false))
				}
				if resp.NextPage == 0 {
					break
				}
				opts.Page = resp.NextPage
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), e.cfg, out, &cliutil.Meta{Total: len(out)})
		},
	}
	cmd.Flags().Int("limit", 30, "최대 개수")
	return cmd
}

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <tag>",
		Short: "Release 하나(본문·자산 포함)를 조회한다. 초안은 태그로 찾지 못한다 — release list로 본다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			e, err := setup(cmd)
			if err != nil {
				return err
			}
			r, _, err := e.client.Repositories.GetReleaseByTag(cmd.Context(), e.owner, e.repo, args[0])
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), e.cfg, newReleaseResult(r, true), nil)
		},
	}
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <tag> [파일…]",
		Short: "Release를 만들고 파일을 자산으로 올린다(태그가 없으면 --target에서 만든다)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			files := args[1:]
			if err := checkFiles(files); err != nil {
				return err
			}
			e, err := setup(cmd)
			if err != nil {
				return err
			}
			f := cmd.Flags()
			title, _ := f.GetString("title")
			notes, _ := f.GetString("notes")
			notesFile, _ := f.GetString("notes-file")
			target, _ := f.GetString("target")
			draft, _ := f.GetBool("draft")
			pre, _ := f.GetBool("prerelease")
			latest, _ := f.GetString("latest")
			generate, _ := f.GetBool("generate-notes")
			if notes != "" && notesFile != "" {
				return fmt.Errorf("--notes와 --notes-file은 함께 줄 수 없습니다")
			}
			if notesFile != "" {
				b, err := os.ReadFile(notesFile)
				if err != nil {
					return err
				}
				notes = string(b)
			}
			switch latest {
			case "", "true", "false", "legacy":
			default:
				return fmt.Errorf("--latest는 true·false·legacy 중 하나입니다")
			}
			if title == "" {
				title = args[0]
			}
			rel := &github.RepositoryRelease{
				TagName: github.Ptr(args[0]), Name: github.Ptr(title), Draft: github.Ptr(draft), Prerelease: github.Ptr(pre),
				GenerateReleaseNotes: github.Ptr(generate),
			}
			if notes != "" {
				rel.Body = github.Ptr(notes)
			}
			if target != "" {
				rel.TargetCommitish = github.Ptr(target)
			}
			if latest != "" {
				rel.MakeLatest = github.Ptr(latest)
			}
			r, _, err := e.client.Repositories.CreateRelease(cmd.Context(), e.owner, e.repo, rel)
			if err != nil {
				return err
			}
			if err := upload(cmd, e, r.GetID(), files, nil); err != nil {
				return fmt.Errorf("Release %s는 만들었지만 자산을 다 올리지 못했습니다(release upload로 이어 올리세요): %w", args[0], err)
			}
			r, _, err = e.client.Repositories.GetRelease(cmd.Context(), e.owner, e.repo, r.GetID())
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), e.cfg, newReleaseResult(r, true), nil)
		},
	}
	cmd.Flags().String("title", "", "제목(기본: 태그)")
	cmd.Flags().String("notes", "", "본문")
	cmd.Flags().String("notes-file", "", "본문 파일")
	cmd.Flags().Bool("generate-notes", false, "GitHub이 본문을 만든다")
	cmd.Flags().String("target", "", "태그가 없을 때 태그를 달 브랜치·커밋")
	cmd.Flags().Bool("draft", false, "초안으로")
	cmd.Flags().Bool("prerelease", false, "사전 릴리스로")
	cmd.Flags().String("latest", "", "Latest 표시: true·false·legacy(기본 GitHub 판단)")
	return cmd
}

func newEditCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "edit <tag>",
		Short: "기존 Release의 본문·제목을 고친다(--notes·--notes-file·--title 중 하나 이상)",
		Long: `기존 Release의 본문(--notes·--notes-file)과 제목(--title)을 고친다. 줄 옵션만 바꾸고 나머지는 그대로 둔다.
초안은 태그로 찾지 못한다 — 초안은 release list로 본다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			f := cmd.Flags()
			title, _ := f.GetString("title")
			notes, _ := f.GetString("notes")
			notesFile, _ := f.GetString("notes-file")
			if f.Changed("notes") && notesFile != "" {
				return fmt.Errorf("--notes와 --notes-file은 함께 줄 수 없습니다")
			}
			if notesFile != "" {
				b, err := os.ReadFile(notesFile)
				if err != nil {
					return err
				}
				notes = string(b)
			}
			setNotes := f.Changed("notes") || notesFile != ""
			if !setNotes && title == "" {
				return fmt.Errorf("--notes·--notes-file·--title 중 하나 이상이 필요합니다")
			}
			e, err := setup(cmd)
			if err != nil {
				return err
			}
			r, _, err := e.client.Repositories.GetReleaseByTag(cmd.Context(), e.owner, e.repo, args[0])
			if err != nil {
				return err
			}
			patch := &github.RepositoryRelease{}
			if setNotes {
				patch.Body = github.Ptr(notes)
			}
			if title != "" {
				patch.Name = github.Ptr(title)
			}
			r, _, err = e.client.Repositories.EditRelease(cmd.Context(), e.owner, e.repo, r.GetID(), patch)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), e.cfg, newReleaseResult(r, true), nil)
		},
	}
	cmd.Flags().String("title", "", "새 제목")
	cmd.Flags().String("notes", "", "새 본문(전체를 바꾼다)")
	cmd.Flags().String("notes-file", "", "새 본문 파일(전체를 바꾼다)")
	return cmd
}

func newUploadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "upload <tag> <파일…>",
		Short: "기존 Release에 파일을 자산으로 올린다(같은 이름이 있으면 거부, --clobber는 허용 목록)",
		Long: `기존 Release에 파일을 자산으로 올린다. 같은 이름의 자산이 이미 있으면 올리지 않고 실패한다.
--clobber는 기존 자산을 지우고 새로 올리는 되돌릴 수 없는 작업이라 기본으로 막혀 있다 —
사람이 ~/.config/hive-cli/allow.yaml의 github-cli 목록에 "release upload --clobber"를 넣어야 열린다.`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clobber, _ := cmd.Flags().GetBool("clobber")
			if clobber {
				if err := cliutil.Guard(cmd, "기존 자산을 지우고 바꾼다", "clobber"); err != nil {
					return err
				}
			}
			files := args[1:]
			if err := checkFiles(files); err != nil {
				return err
			}
			e, err := setup(cmd)
			if err != nil {
				return err
			}
			r, _, err := e.client.Repositories.GetReleaseByTag(cmd.Context(), e.owner, e.repo, args[0])
			if err != nil {
				return err
			}
			existing := map[string]int64{}
			for _, a := range r.Assets {
				existing[a.GetName()] = a.GetID()
			}
			for _, f := range files {
				if _, ok := existing[filepath.Base(f)]; ok && !clobber {
					return fmt.Errorf("자산 %s가 이미 있습니다 — 바꾸려면 --clobber(허용 목록 필요)", filepath.Base(f))
				}
			}
			if err := upload(cmd, e, r.GetID(), files, existingOrNil(clobber, existing)); err != nil {
				return err
			}
			r, _, err = e.client.Repositories.GetRelease(cmd.Context(), e.owner, e.repo, r.GetID())
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), e.cfg, newReleaseResult(r, false), nil)
		},
	}
	cmd.Flags().Bool("clobber", false, "같은 이름의 기존 자산을 지우고 바꾼다(기본으로 막힘 — 허용 목록)")
	return cmd
}

func existingOrNil(clobber bool, m map[string]int64) map[string]int64 {
	if clobber {
		return m
	}
	return nil
}

func checkFiles(files []string) error {
	seen := map[string]bool{}
	for _, f := range files {
		st, err := os.Stat(f)
		if err != nil {
			return err
		}
		if st.IsDir() {
			return fmt.Errorf("%s는 디렉터리입니다", f)
		}
		b := filepath.Base(f)
		if seen[b] {
			return fmt.Errorf("같은 이름의 파일이 두 번 있습니다: %s", b)
		}
		seen[b] = true
	}
	return nil
}

// upload sends files as assets of release id. replace maps an existing asset
// name to its id; it is non-nil only for --clobber (already allowed by the
// guard) and those assets are deleted right before their replacement goes up.
func upload(cmd *cobra.Command, e *env, id int64, files []string, replace map[string]int64) error {
	for _, path := range files {
		name := filepath.Base(path)
		if old, ok := replace[name]; ok {
			if _, err := e.client.Repositories.DeleteReleaseAsset(cmd.Context(), e.owner, e.repo, old); err != nil {
				return fmt.Errorf("기존 자산 %s 지우기: %w", name, err)
			}
		}
		fh, err := os.Open(path)
		if err != nil {
			return err
		}
		_, _, err = e.client.Repositories.UploadReleaseAsset(cmd.Context(), e.owner, e.repo, id, &github.UploadOptions{Name: name}, fh)
		_ = fh.Close()
		if err != nil {
			return fmt.Errorf("%s 올리기: %w", name, err)
		}
	}
	return nil
}
