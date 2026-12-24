package web

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/easydev-org/easy-agent-core/arp"
)

func TestWebStatelessShared(t *testing.T) {
	svc := New(NewFake())
	rs := arp.NewMemoryRoleStore()
	rid := WebType
	rs.Set(WebType, rid, "watcher")
	srv := arp.NewLocalServer(svc.ARP(), arp.Options{RoleStore: rs}, nil)
	n := 0
	call := func(method string, args any) arp.ResultPayload {
		raw, _ := json.Marshal(args)
		n++
		id := fmt.Sprintf("c_%s_%d", method, n)
		return srv.Dispatch(arp.Caller{}, id, WebType, rid, method, raw, id, 3000)
	}
	if rp := call("search", map[string]any{"query": "easy-agent"}); !rp.OK {
		t.Fatalf("search failed: %+v", rp.Error)
	}
	if rp := call("fetch", map[string]any{"url": "https://example.com/"}); !rp.OK {
		t.Fatalf("fetch failed: %+v", rp.Error)
	}
	if rp := call("fetch", map[string]any{"url": "ftp://example.com/x"}); rp.OK || rp.Error == nil || rp.Error.Code != arp.ErrInvalidArgs {
		t.Fatalf("expected invalid_args for ftp url: %+v", rp.Error)
	}
	if rp := call("search", map[string]any{"query": ""}); rp.OK || rp.Error == nil || rp.Error.Code != arp.ErrInvalidArgs {
		t.Fatalf("expected invalid_args for empty query: %+v", rp.Error)
	}
}
