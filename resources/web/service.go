package web

import (
	"github.com/easydev-org/easy-agent-core/arp"
)

const (
	ServiceID = "web-res"
	WebType   = "web"
)

type Service struct {
	be  Backend
	svc *arp.Service
}

func New(be Backend) *Service {
	if be == nil {
		be = NewFake()
	}
	s := &Service{be: be}
	svc := arp.New(ServiceID, "0.0.1")
	svc.Description = "Stateless web resource: search + fetch (no state, shared)."
	svc.Descriptions = arp.L("Stateless web resource: search + fetch (no state, shared).", "无状态 Web 资源：搜索 + 抓取（不保存状态，共享）。")
	svc.Resource(arp.ResourceType{Type: WebType, Stateful: false,
		Description:  "Web search/fetch. Resource id: web (shared, stateless).",
		Descriptions: arp.L("Web search/fetch. Resource id: web (shared, stateless).", "Web 搜索/抓取。资源 ID：web（共享、无状态）。")})
	svc.Roles(WebType, map[string]arp.Role{
		"watcher": {Level: 10, Description: "read-only web access (search, fetch)",
			Descriptions: arp.L("read-only web access (search, fetch)", "只读 Web 访问（search、fetch）")},
	})
	svc.Messages(map[string]arp.L10n{
		"web.search_failed": arp.L("web search failed: %s", "Web 搜索失败：%s"),
		"web.fetch_failed":  arp.L("web fetch failed: %s", "Web 抓取失败：%s"),
	})
	s.svc = svc

	arp.TypedMethod(svc, WebType, arp.Method{MethodID: "search", Effect: "read", RequiredScope: "web:read", RequiredRole: "watcher", TimeoutMS: 30000,
		Description:  "Search the web. Returns title/url/snippet results.",
		Descriptions: arp.L("Search the web. Returns title/url/snippet results.", "搜索网页，返回标题/URL/摘要结果。")},
		func(ctx *arp.Ctx, a SearchArgs) (any, *arp.Error) {
			res, err := s.be.Search(ctx.Cancel, a.Query, a.Limit)
			if err != nil {
				return nil, ctx.NewLocalizedError(arp.ErrUnavailable, "web.search_failed", map[string]any{"cause": err.Error()}, err.Error())
			}
			return map[string]any{"query": a.Query, "results": res}, nil
		})
	arp.TypedMethod(svc, WebType, arp.Method{MethodID: "fetch", Effect: "read", RequiredScope: "web:read", RequiredRole: "watcher", TimeoutMS: 60000,
		Description:  "Fetch a URL and return its text (HTML stripped to text, capped at 2 MiB).",
		Descriptions: arp.L("Fetch a URL and return its text (HTML stripped to text, capped at 2 MiB).", "抓取 URL 并返回其文本（HTML 转为纯文本，上限 2 MiB）。")},
		func(ctx *arp.Ctx, a FetchArgs) (any, *arp.Error) {
			p, err := s.be.Fetch(ctx.Cancel, a.URL)
			if err != nil {
				return nil, ctx.NewLocalizedError(arp.ErrNotFound, "web.fetch_failed", map[string]any{"url": a.URL}, err.Error())
			}
			return map[string]any{"page": p}, nil
		})
	return s
}

func (s *Service) ARP() *arp.Service { return s.svc }

type SearchArgs struct {
	Query string `json:"query" validate:"required,minlen=1,maxlen=500,desc=search query,desc_zh=搜索关键词"`
	Limit int    `json:"limit" validate:"optional,min=1,max=50,desc=max results (1-50),desc_zh=最大结果数（1-50）"`
}

type FetchArgs struct {
	URL string `json:"url" validate:"required,minlen=8,maxlen=2048,pattern=^https?://,desc=URL to fetch (http/https),desc_zh=要抓取的 URL（http/https）"`
}
