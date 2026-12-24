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
	svc := arp.New(ServiceID, "1.0.0")
	svc.Description = "Stateless web resource: search + fetch (no state, shared)."
	svc.Resource(arp.ResourceType{Type: WebType, Stateful: false,
		Description: "Web search/fetch. Resource id: web (shared, stateless)."})
	svc.Roles(WebType, map[string]arp.Role{
		"watcher": {Level: 10, Description: "read-only web access (search, fetch)"},
	})
	s.svc = svc

	arp.TypedMethod(svc, WebType, arp.Method{MethodID: "search", Effect: "read", RequiredScope: "web:read", RequiredRole: "watcher", TimeoutMS: 30000,
		Description: "Search the web. Returns title/url/snippet results."},
		func(ctx *arp.Ctx, a SearchArgs) (any, *arp.Error) {
			res, err := s.be.Search(ctx.Cancel, a.Query, a.Limit)
			if err != nil {
				return nil, arp.NewError(arp.ErrUnavailable, err.Error(), nil)
			}
			return map[string]any{"query": a.Query, "results": res}, nil
		})
	arp.TypedMethod(svc, WebType, arp.Method{MethodID: "fetch", Effect: "read", RequiredScope: "web:read", RequiredRole: "watcher", TimeoutMS: 60000,
		Description: "Fetch a URL and return its text (HTML stripped to text, capped at 2 MiB)."},
		func(ctx *arp.Ctx, a FetchArgs) (any, *arp.Error) {
			p, err := s.be.Fetch(ctx.Cancel, a.URL)
			if err != nil {
				return nil, arp.NewError(arp.ErrNotFound, err.Error(), map[string]any{"url": a.URL})
			}
			return map[string]any{"page": p}, nil
		})
	return s
}

func (s *Service) ARP() *arp.Service { return s.svc }

type SearchArgs struct {
	Query string `json:"query" validate:"required,minlen=1,maxlen=500"`
	Limit int    `json:"limit" validate:"optional,min=1,max=50"`
}

type FetchArgs struct {
	URL string `json:"url" validate:"required,minlen=8,maxlen=2048,pattern=^https?://"`
}
