// web-res: stateless web resource service (ARP over NATS).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"net/http"
	"os"

	"github.com/easydev-org/easy-agent-core/arp"
	"github.com/easydev-org/easy-agent-web-res/resources/web"
	"github.com/nats-io/nats.go"
)

func main() {
	var (
		addr    = flag.String("addr", ":8093", "admin HTTP address")
		natsURL = flag.String("nats", "nats://127.0.0.1:4222", "NATS URL")
		real    = flag.Bool("real", false, "use real HTTP fetch backend (default: fake)")
	)
	flag.Parse()
	var be web.Backend = web.NewFake()
	if *real {
		be = web.NewHTTP()
	}
	svc := web.New(be)
	nc, err := nats.Connect(*natsURL, nats.Name("arp:"+web.ServiceID))
	if err != nil {
		slog.Error("nats connect", "err", err)
		os.Exit(1)
	}
	srv := arp.NewServer(svc.ARP(), arp.Options{NATSConn: nc})
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "service": web.ServiceID, "real": *real})
		})
		slog.Info("web-res admin listening", "addr", *addr)
		_ = http.ListenAndServe(*addr, mux)
	}()
	slog.Info("web-res starting", "nats", *natsURL, "real", *real)
	if err := srv.Run(context.Background()); err != nil {
		slog.Error("arp run", "err", err)
		os.Exit(1)
	}
}
