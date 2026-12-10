// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/brave/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/brave"
)

// suggestResult는 `suggest`의 결과다.
type suggestResult struct {
	Query     string             `json:"query" yaml:"query"`
	Results   []brave.Suggestion `json:"results" yaml:"results"`
	RateLimit *brave.RateLimit   `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty"`
}

func (r suggestResult) Header() []string { return []string{"SUGGESTION", "TITLE", "DESCRIPTION"} }
func (r suggestResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Results))
	for _, x := range r.Results {
		rows = append(rows, []string{x.Query, clip(x.Title, 40), clip(x.Description, 60)})
	}
	return rows
}

func newSuggestCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "suggest <검색어…>",
		Short: "검색어 자동완성(suggest/search)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q, err := queryOf(args)
			if err != nil {
				return err
			}
			return run(cmd, func(ctx context.Context, cfg *config.Config, c *brave.Client) (any, *meta, error) {
				f := cmd.Flags()
				o := brave.SuggestOptions{Country: cfg.Country, Lang: cfg.SearchLang}
				if v, _ := f.GetString("country"); v != "" {
					o.Country = v
				}
				if v, _ := f.GetString("lang"); v != "" {
					o.Lang = v
				}
				o.Count, _ = f.GetInt("count")
				o.Rich, _ = f.GetBool("rich")
				r, err := c.Suggest(ctx, q, o)
				if err != nil {
					return nil, nil, err
				}
				res := r.Results
				if res == nil {
					res = []brave.Suggestion{}
				}
				return suggestResult{Query: r.Query.Original, Results: res, RateLimit: rl(r.RateLimit)}, &meta{Total: len(res)}, nil
			})
		},
	}
	f := cmd.Flags()
	f.Int("count", 0, "후보 수(최대 20)")
	f.String("country", "", "국가 코드")
	f.String("lang", "", "언어(ko·en …)")
	f.Bool("rich", false, "엔터티 정보까지(요금제가 허용할 때)")
	return cmd
}

// spellResult는 `spellcheck`의 결과다.
type spellResult struct {
	Query     string           `json:"query" yaml:"query"`
	Corrected []string         `json:"corrected" yaml:"corrected"`
	RateLimit *brave.RateLimit `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty"`
}

func (r spellResult) Header() []string { return []string{"ORIGINAL", "CORRECTED"} }
func (r spellResult) Rows() [][]string {
	return [][]string{{r.Query, strings.Join(r.Corrected, ", ")}}
}

func newSpellcheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "spellcheck <검색어…>",
		Short: "맞춤법 교정(spellcheck/search)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q, err := queryOf(args)
			if err != nil {
				return err
			}
			return run(cmd, func(ctx context.Context, cfg *config.Config, c *brave.Client) (any, *meta, error) {
				country, _ := cmd.Flags().GetString("country")
				lang, _ := cmd.Flags().GetString("lang")
				if country == "" {
					country = cfg.Country
				}
				if lang == "" {
					lang = cfg.SearchLang
				}
				r, err := c.Spellcheck(ctx, q, country, lang)
				if err != nil {
					return nil, nil, err
				}
				out := spellResult{Query: r.Query.Original, Corrected: []string{}, RateLimit: rl(r.RateLimit)}
				for _, x := range r.Results {
					out.Corrected = append(out.Corrected, x.Query)
				}
				return out, &meta{Total: len(out.Corrected)}, nil
			})
		},
	}
	cmd.Flags().String("country", "", "국가 코드")
	cmd.Flags().String("lang", "", "언어(ko·en …)")
	return cmd
}

// summaryResult는 `summarize`의 결과다. 요약 본문은 구조가 요금제·질의에 따라 달라 원문 JSON이다.
type summaryResult struct {
	Key        string           `json:"key" yaml:"key"`
	Status     string           `json:"status,omitempty" yaml:"status,omitempty"`
	Title      string           `json:"title,omitempty" yaml:"title,omitempty"`
	Text       string           `json:"text,omitempty" yaml:"text,omitempty"`
	Summary    json.RawMessage  `json:"summary,omitempty" yaml:"-"`
	Followups  json.RawMessage  `json:"followups,omitempty" yaml:"-"`
	EntityInfo json.RawMessage  `json:"entities_infos,omitempty" yaml:"-"`
	RateLimit  *brave.RateLimit `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty"`
}

// summaryText는 summary 조각 배열에서 type=token 조각의 data를 이어 읽을 수 있는 글로 만든다.
func summaryText(raw json.RawMessage) string {
	var parts []struct {
		Type string `json:"type"`
		Data any    `json:"data"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return ""
	}
	var b strings.Builder
	for _, p := range parts {
		if s, ok := p.Data.(string); ok && (p.Type == "token" || p.Type == "text") {
			b.WriteString(s)
		}
	}
	return b.String()
}

func newSummarizeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "summarize [검색어…]",
		Short: "검색 결과 요약(summarizer/search) — 요금제가 허용할 때",
		Long: `검색어를 주면 웹 검색을 summary=1로 불러 요약 키를 얻고 그 요약을 읽는다.
이미 키가 있으면 --key <키>로 바로 읽는다(web --summary가 돌려준 summarizer_key).
요약은 요금제(Pro 이상 등)가 허용해야 한다. 안 되면 403·422가 와 auth·invalid_argument 오류가 된다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			key, _ := cmd.Flags().GetString("key")
			if key == "" && len(args) == 0 {
				return argf("검색어나 --key 중 하나가 필요합니다")
			}
			if key != "" && len(args) > 0 {
				return argf("검색어와 --key를 함께 쓸 수 없습니다")
			}
			return run(cmd, func(ctx context.Context, cfg *config.Config, c *brave.Client) (any, *meta, error) {
				var last brave.RateLimit
				if key == "" {
					q, err := queryOf(args)
					if err != nil {
						return nil, nil, err
					}
					yes := true
					o := searchOptions(cmd, cfg)
					o.Summary = &yes
					o.ResultFilter = "summarizer"
					r, err := c.WebSearch(ctx, q, o)
					if err != nil {
						return nil, nil, err
					}
					last = r.RateLimit
					if r.Summarizer == nil || r.Summarizer.Key == "" {
						return nil, nil, argf("이 검색어에는 요약 키가 없습니다(요약이 없는 질의이거나 요금제가 요약을 허용하지 않습니다)")
					}
					key = r.Summarizer.Key
				}
				entity, _ := cmd.Flags().GetBool("entity-info")
				s, err := c.Summarizer(ctx, key, entity)
				if err != nil {
					return nil, nil, err
				}
				if s.RateLimit != (brave.RateLimit{}) {
					last = s.RateLimit
				}
				return summaryResult{
					Key: key, Status: s.Status, Title: s.Title, Text: summaryText(s.Summary),
					Summary: s.Summary, Followups: s.Followups, EntityInfo: s.EntityInfo, RateLimit: rl(last),
				}, nil, nil
			})
		},
	}
	f := cmd.Flags()
	f.String("key", "", "이미 받은 요약 키")
	f.Bool("entity-info", false, "엔터티 정보 포함")
	f.String("country", "", "국가 코드")
	f.String("search-lang", "", "검색 언어")
	f.String("ui-lang", "", "UI 언어")
	f.String("safesearch", "", "off|moderate|strict")
	f.String("freshness", "", "pd|pw|pm|py 또는 기간")
	return cmd
}

func newLocalCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "local",
		Short: "지역 장소 상세·설명(local/pois, local/descriptions) — 요금제가 허용할 때",
		Long:  "웹 검색(--result-filter locations) 결과의 장소 id로 상세와 설명을 읽는다. 결과는 원문 JSON이다.",
	}
	cmd.AddCommand(newLocalByIDsCmd("pois", "장소 상세(local/pois)", false))
	cmd.AddCommand(newLocalByIDsCmd("descriptions", "장소 설명(local/descriptions)", true))
	return cmd
}

func newLocalByIDsCmd(name, short string, desc bool) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <id…>",
		Short: short,
		Args:  cobra.RangeArgs(1, 20),
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, func(ctx context.Context, cfg *config.Config, c *brave.Client) (any, *meta, error) {
				var raw json.RawMessage
				var limit brave.RateLimit
				var err error
				if desc {
					raw, limit, err = c.LocalDescriptions(ctx, args)
				} else {
					raw, limit, err = c.LocalPOIs(ctx, args)
				}
				if err != nil {
					return nil, nil, err
				}
				_ = limit
				return raw, nil, nil
			})
		},
	}
}
