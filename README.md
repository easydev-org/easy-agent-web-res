# easy-agent-web-res

Stateless **web** resource service for easy-agent (ARP v1 over NATS):
- `web.search` — search the web (returns results; dev uses an in-memory Fake, real backend = search API)
- `web.fetch` — fetch a URL and return extracted text/HTML (dev: Fake; real: HTTP GET with allowlist/size limits)

Resource id: `web.search` (shared, stateless). Role: `watcher` can call both read methods.
No state, no session, no events (shared by any Agent granted the resource).
