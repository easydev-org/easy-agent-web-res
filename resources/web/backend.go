// Package web is the stateless web resource: search + fetch.
package web

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Backend interface {
	Search(ctx context.Context, query string, limit int) ([]Result, error)
	Fetch(ctx context.Context, url string) (Page, error)
}

type Result struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

type Page struct {
	URL        string `json:"url"`
	Status     int    `json:"status"`
	MediaType  string `json:"media_type"`
	Title      string `json:"title,omitempty"`
	Text       string `json:"text"`
	Truncated  bool   `json:"truncated"`
}

// Fake is the dev backend.
type Fake struct {
	mu    sync.Mutex
	pages map[string]Page
}

func NewFake() *Fake {
	return &Fake{pages: map[string]Page{
		"https://example.com/": {URL: "https://example.com/", Status: 200, MediaType: "text/html", Title: "Example Domain", Text: "Example Domain — this domain is for use in examples."},
	}}
}

func (f *Fake) Search(_ context.Context, query string, limit int) ([]Result, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("query is required")
	}
	out := []Result{
		{Title: "Example Domain", URL: "https://example.com/", Snippet: "Example Domain — this domain is for use in examples."},
		{Title: "Search: " + query, URL: "https://example.com/search?q=" + strings.ReplaceAll(query, " ", "+"), Snippet: "fake result for " + query},
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *Fake) Fetch(_ context.Context, url string) (Page, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p, ok := f.pages[url]; ok {
		return p, nil
	}
	return Page{}, fmt.Errorf("url not found in fake backend: %s", url)
}

// HTTP is the real backend: plain HTTP GET, strips tags to text, caps size.
type HTTP struct {
	Client   *http.Client
	MaxBytes int64
}

func NewHTTP() *HTTP {
	return &HTTP{Client: &http.Client{Timeout: 20 * time.Second}, MaxBytes: 2 << 20}
}

func (h *HTTP) Search(ctx context.Context, query string, limit int) ([]Result, error) {
	return nil, fmt.Errorf("real search backend not configured (use -fake)")
}

func (h *HTTP) Fetch(ctx context.Context, url string) (Page, error) {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return Page{}, fmt.Errorf("only http(s) URLs are allowed")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Page{}, err
	}
	resp, err := h.Client.Do(req)
	if err != nil {
		return Page{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, h.MaxBytes+1))
	if err != nil {
		return Page{}, err
	}
	trunc := int64(len(body)) > h.MaxBytes
	if trunc {
		body = body[:h.MaxBytes]
	}
	ct := resp.Header.Get("Content-Type")
	text := string(body)
	title := ""
	if strings.HasPrefix(ct, "text/html") {
		title, text = extractHTML(string(body))
	} else if !strings.HasPrefix(ct, "text/") && !strings.Contains(ct, "json") {
		return Page{}, fmt.Errorf("unsupported content type %q (only text/html/json allowed)", ct)
	}
	return Page{URL: url, Status: resp.StatusCode, MediaType: ct, Title: title, Text: text, Truncated: trunc}, nil
}

func extractHTML(s string) (title, text string) {
	lower := strings.ToLower(s)
	if i := strings.Index(lower, "<title"); i >= 0 {
		if j := strings.Index(lower[i:], ">"); j >= 0 {
			rest := s[i+j+1:]
			if k := strings.Index(strings.ToLower(rest), "</title>"); k >= 0 {
				title = strings.TrimSpace(rest[:k])
			}
		}
	}
	var b strings.Builder
	in := false
	for _, r := range s {
		switch r {
		case '<':
			in = true
		case '>':
			in = false
		default:
			if !in {
				b.WriteRune(r)
			}
		}
	}
	text = strings.Join(strings.Fields(b.String()), " ")
	if len(text) > 200000 {
		text = text[:200000]
	}
	return title, text
}
