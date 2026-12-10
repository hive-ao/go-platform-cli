// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"context"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/brave/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/brave"
)

// addSearchFlags는 검색 계열 공통 플래그를 단다.
func addSearchFlags(cmd *cobra.Command, countHelp string) {
	f := cmd.Flags()
	f.Int("count", 0, countHelp)
	f.Int("offset", 0, "페이지 번호(0부터)")
	f.String("country", "", "국가 코드(KR·US·ALL …, 설정 country가 기본)")
	f.String("search-lang", "", "검색 언어(ko·en …)")
	f.String("ui-lang", "", "UI 언어(ko-KR …)")
	f.String("safesearch", "", "off|moderate|strict")
	f.String("freshness", "", "pd(하루)|pw(주)|pm(달)|py(해) 또는 YYYY-MM-DDtoYYYY-MM-DD")
	f.Bool("spellcheck", true, "질의 맞춤법 교정(--spellcheck=false로 끈다)")
}

// searchOptions는 플래그와 설정 기본값으로 SearchOptions를 만든다. 플래그가 설정을 이긴다.
func searchOptions(cmd *cobra.Command, cfg *config.Config) brave.SearchOptions {
	f := cmd.Flags()
	pick := func(flag, def string) string {
		if v, _ := f.GetString(flag); v != "" {
			return v
		}
		return def
	}
	o := brave.SearchOptions{
		Country:    pick("country", cfg.Country),
		SearchLang: pick("search-lang", cfg.SearchLang),
		UILang:     pick("ui-lang", cfg.UILang),
		SafeSearch: pick("safesearch", cfg.SafeSearch),
	}
	o.Freshness, _ = f.GetString("freshness")
	o.Count, _ = f.GetInt("count")
	o.Offset, _ = f.GetInt("offset")
	if f.Changed("spellcheck") {
		v, _ := f.GetBool("spellcheck")
		o.Spellcheck = &v
	}
	return o
}

func queryOf(args []string) (string, error) {
	q := strings.TrimSpace(strings.Join(args, " "))
	if q == "" {
		return "", argf("검색어가 비어 있습니다")
	}
	return q, nil
}

// hit는 사람용 표의 한 행이다.
type hit struct {
	Kind, Title, URL, Age, Desc string
}

type hitTable struct{ hits []hit }

func (t hitTable) Header() []string { return []string{"TYPE", "TITLE", "URL", "AGE", "DESCRIPTION"} }
func (t hitTable) Rows() [][]string {
	rows := make([][]string, 0, len(t.hits))
	for _, h := range t.hits {
		rows = append(rows, []string{h.Kind, clip(h.Title, 50), h.URL, h.Age, clip(h.Desc, 70)})
	}
	return rows
}

// webResult는 `web`의 결과다. 사람용 출력은 표, JSON·YAML·에이전트는 구조 그대로다.
type webResult struct {
	Query         brave.QueryInfo     `json:"query" yaml:"query"`
	Web           []brave.WebResult   `json:"web,omitempty" yaml:"web,omitempty"`
	News          []brave.NewsResult  `json:"news,omitempty" yaml:"news,omitempty"`
	Videos        []brave.VideoResult `json:"videos,omitempty" yaml:"videos,omitempty"`
	SummarizerKey string              `json:"summarizer_key,omitempty" yaml:"summarizer_key,omitempty"`
	RateLimit     *brave.RateLimit    `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty"`
}

func (r webResult) table() hitTable {
	var t hitTable
	for _, x := range r.Web {
		t.hits = append(t.hits, hit{"web", x.Title, x.URL, x.Age, x.Description})
	}
	for _, x := range r.News {
		t.hits = append(t.hits, hit{"news", x.Title, x.URL, x.Age, x.Description})
	}
	for _, x := range r.Videos {
		t.hits = append(t.hits, hit{"video", x.Title, x.URL, x.Age, x.Description})
	}
	return t
}

// Header·Rows는 output.Tabler다.
func (r webResult) Header() []string { return r.table().Header() }
func (r webResult) Rows() [][]string { return r.table().Rows() }

func newWebCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "web <검색어…>",
		Short: "웹 검색(web/search) — 웹·뉴스·동영상 결과와 요약 키",
		Long: `웹 검색을 한다. 응답에 뉴스·동영상 블록이 섞여 올 수 있다(--result-filter로 고른다).
--summary를 주면 요약 키를 받는다(요금제가 허용할 때). 키는 'brave-cli summarize --key <키>'에 쓴다.
결과 수는 최대 20, --offset은 최대 9다.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q, err := queryOf(args)
			if err != nil {
				return err
			}
			return run(cmd, func(ctx context.Context, cfg *config.Config, c *brave.Client) (any, *meta, error) {
				o := searchOptions(cmd, cfg)
				o.ResultFilter, _ = cmd.Flags().GetString("result-filter")
				o.Goggles, _ = cmd.Flags().GetString("goggles")
				o.Units, _ = cmd.Flags().GetString("units")
				if v, _ := cmd.Flags().GetBool("extra-snippets"); v {
					o.ExtraSnippets = &v
				}
				if v, _ := cmd.Flags().GetBool("summary"); v {
					o.Summary = &v
				}
				resp, err := c.WebSearch(ctx, q, o)
				if err != nil {
					return nil, nil, err
				}
				return toWebResult(resp), &meta{Total: total(resp), Truncated: resp.Query.MoreResults}, nil
			})
		},
	}
	addSearchFlags(cmd, "결과 수(최대 20)")
	f := cmd.Flags()
	f.String("result-filter", "", "결과 종류를 쉼표로(web,news,videos,discussions,faq,infobox,locations …)")
	f.String("goggles", "", "Goggles URL 또는 정의(순위 재조정)")
	f.String("units", "", "metric|imperial")
	f.Bool("extra-snippets", false, "추가 발췌문(요금제가 허용할 때)")
	f.Bool("summary", false, "요약 키를 받는다(요금제가 허용할 때)")
	return cmd
}

func toWebResult(r *brave.WebResponse) webResult {
	out := webResult{Query: r.Query, RateLimit: rl(r.RateLimit)}
	if r.Web != nil {
		out.Web = r.Web.Results
	}
	if r.News != nil {
		out.News = r.News.Results
	}
	if r.Videos != nil {
		out.Videos = r.Videos.Results
	}
	if r.Summarizer != nil {
		out.SummarizerKey = r.Summarizer.Key
	}
	return out
}

func total(r *brave.WebResponse) int {
	n := 0
	if r.Web != nil {
		n += len(r.Web.Results)
	}
	if r.News != nil {
		n += len(r.News.Results)
	}
	if r.Videos != nil {
		n += len(r.Videos.Results)
	}
	return n
}

// newsResult는 `news`의 결과다.
type newsResult struct {
	Query     brave.QueryInfo    `json:"query" yaml:"query"`
	Results   []brave.NewsResult `json:"results" yaml:"results"`
	RateLimit *brave.RateLimit   `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty"`
}

func (r newsResult) Header() []string { return []string{"TITLE", "SOURCE", "AGE", "URL"} }
func (r newsResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Results))
	for _, x := range r.Results {
		rows = append(rows, []string{clip(x.Title, 60), x.Source, x.Age, x.URL})
	}
	return rows
}

func newNewsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "news <검색어…>",
		Short: "뉴스 검색(news/search)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q, err := queryOf(args)
			if err != nil {
				return err
			}
			return run(cmd, func(ctx context.Context, cfg *config.Config, c *brave.Client) (any, *meta, error) {
				o := searchOptions(cmd, cfg)
				if v, _ := cmd.Flags().GetBool("extra-snippets"); v {
					o.ExtraSnippets = &v
				}
				r, err := c.NewsSearch(ctx, q, o)
				if err != nil {
					return nil, nil, err
				}
				res := r.Results
				if res == nil {
					res = []brave.NewsResult{}
				}
				return newsResult{Query: r.Query, Results: res, RateLimit: rl(r.RateLimit)}, &meta{Total: len(res), Truncated: r.Query.MoreResults}, nil
			})
		},
	}
	addSearchFlags(cmd, "결과 수(최대 50)")
	cmd.Flags().Bool("extra-snippets", false, "추가 발췌문(요금제가 허용할 때)")
	return cmd
}

// imageResult는 `images`의 결과다.
type imageResult struct {
	Query     brave.QueryInfo     `json:"query" yaml:"query"`
	Results   []brave.ImageResult `json:"results" yaml:"results"`
	RateLimit *brave.RateLimit    `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty"`
}

func (r imageResult) Header() []string { return []string{"TITLE", "SOURCE", "IMAGE", "PAGE"} }
func (r imageResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Results))
	for _, x := range r.Results {
		img := ""
		if x.Properties != nil {
			img = x.Properties.URL
		}
		rows = append(rows, []string{clip(x.Title, 50), x.Source, img, x.URL})
	}
	return rows
}

func newImagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "images <검색어…>",
		Short: "이미지 검색(images/search)",
		Long:  "이미지 검색을 한다. --safesearch는 off 또는 strict만 받는다(기본 strict).",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q, err := queryOf(args)
			if err != nil {
				return err
			}
			return run(cmd, func(ctx context.Context, cfg *config.Config, c *brave.Client) (any, *meta, error) {
				o := searchOptions(cmd, cfg)
				// 이미지 API는 offset·ui_lang·freshness를 받지 않는다. 보내면 422가 될 수 있어 뺀다.
				o.Offset, o.UILang, o.Freshness = 0, "", ""
				if o.SafeSearch == "moderate" {
					return nil, nil, argf("이미지 검색의 --safesearch는 off 또는 strict만 받습니다")
				}
				r, err := c.ImageSearch(ctx, q, o)
				if err != nil {
					return nil, nil, err
				}
				res := r.Results
				if res == nil {
					res = []brave.ImageResult{}
				}
				return imageResult{Query: r.Query, Results: res, RateLimit: rl(r.RateLimit)}, &meta{Total: len(res)}, nil
			})
		},
	}
	addSearchFlags(cmd, "결과 수(최대 200)")
	return cmd
}

// videoResult는 `videos`의 결과다.
type videoResult struct {
	Query     brave.QueryInfo     `json:"query" yaml:"query"`
	Results   []brave.VideoResult `json:"results" yaml:"results"`
	RateLimit *brave.RateLimit    `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty"`
}

func (r videoResult) Header() []string { return []string{"TITLE", "DURATION", "AGE", "URL"} }
func (r videoResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Results))
	for _, x := range r.Results {
		rows = append(rows, []string{clip(x.Title, 60), x.Duration, x.Age, x.URL})
	}
	return rows
}

func newVideosCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "videos <검색어…>",
		Short: "동영상 검색(videos/search)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q, err := queryOf(args)
			if err != nil {
				return err
			}
			return run(cmd, func(ctx context.Context, cfg *config.Config, c *brave.Client) (any, *meta, error) {
				r, err := c.VideoSearch(ctx, q, searchOptions(cmd, cfg))
				if err != nil {
					return nil, nil, err
				}
				res := r.Results
				if res == nil {
					res = []brave.VideoResult{}
				}
				return videoResult{Query: r.Query, Results: res, RateLimit: rl(r.RateLimit)}, &meta{Total: len(res), Truncated: r.Query.MoreResults}, nil
			})
		},
	}
	addSearchFlags(cmd, "결과 수(최대 50)")
	return cmd
}
