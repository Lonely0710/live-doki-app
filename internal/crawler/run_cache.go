package crawler

import (
	"context"
	"sync"
	"time"

	"livedoki/internal/normalize"
	"livedoki/internal/sources"
)

// runKey identifies a request by normalized URL and conditional validators.
type runKey struct {
	url      string
	etag     string
	modified string
}

// runGetter deduplicates identical requests (including matching conditional
// validators) across concurrent sources during a single RunOnce (for example,
// LIVE and NEWS sharing the same tour feature page). Errors are never cached.
type runGetter struct {
	base sources.Getter

	mu       sync.Mutex
	inflight map[runKey]*runCall
	done     map[runKey]*sources.Response
	full     map[string]*sources.Response
}

type runCall struct {
	done chan struct{}
	resp *sources.Response
	err  error
}

func newRunGetter(base sources.Getter) *runGetter {
	return &runGetter{
		base:     base,
		inflight: map[runKey]*runCall{},
		done:     map[runKey]*sources.Response{},
		full:     map[string]*sources.Response{},
	}
}

func (g *runGetter) Get(ctx context.Context, raw string) (*sources.Response, error) {
	return g.fetch(ctx, raw, "", "", 0, normalRequest)
}

func (g *runGetter) GetPage(ctx context.Context, raw, etag, modified string) (*sources.Response, error) {
	return g.fetch(ctx, raw, etag, modified, 0, websiteRequest)
}

func (g *runGetter) GetWebsitePage(ctx context.Context, raw, etag, modified string, spacing time.Duration) (*sources.Response, error) {
	return g.fetch(ctx, raw, etag, modified, spacing, websiteRequest)
}

type requestKind int

const (
	normalRequest requestKind = iota
	websiteRequest
	referenceRequest
)

func (g *runGetter) GetReference(ctx context.Context, raw string) (*sources.Response, error) {
	return g.fetch(ctx, raw, "", "", 0, referenceRequest)
}

func (g *runGetter) doBase(ctx context.Context, raw, etag, modified string, spacing time.Duration, kind requestKind) (*sources.Response, error) {
	if kind == referenceRequest {
		if rg, ok := g.base.(interface {
			GetReference(context.Context, string) (*sources.Response, error)
		}); ok {
			return rg.GetReference(ctx, raw)
		}
	}
	if kind != normalRequest {
		if wg, ok := g.base.(interface {
			GetWebsitePage(context.Context, string, string, string, time.Duration) (*sources.Response, error)
		}); ok {
			return wg.GetWebsitePage(ctx, raw, etag, modified, spacing)
		}
		if pg, ok := g.base.(interface {
			GetPage(context.Context, string, string, string) (*sources.Response, error)
		}); ok {
			return pg.GetPage(ctx, raw, etag, modified)
		}
	}
	return g.base.Get(ctx, raw)
}

func cloneResponse(r *sources.Response) *sources.Response {
	if r == nil {
		return nil
	}
	cp := *r
	return &cp
}

func (g *runGetter) fetch(ctx context.Context, raw, etag, modified string, spacing time.Duration, kind requestKind) (*sources.Response, error) {
	urlKey := normalize.URL(raw)
	if kind == referenceRequest {
		urlKey = "reference:" + urlKey
	}
	key := runKey{url: urlKey, etag: etag, modified: modified}
	g.mu.Lock()
	if resp, ok := g.full[urlKey]; ok {
		g.mu.Unlock()
		return cloneResponse(resp), nil
	}
	if resp, ok := g.done[key]; ok {
		g.mu.Unlock()
		return cloneResponse(resp), nil
	}
	if call, ok := g.inflight[key]; ok {
		g.mu.Unlock()
		select {
		case <-call.done:
			return cloneResponse(call.resp), call.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	call := &runCall{done: make(chan struct{})}
	g.inflight[key] = call
	g.mu.Unlock()

	resp, err := g.doBase(ctx, raw, etag, modified, spacing, kind)

	g.mu.Lock()
	delete(g.inflight, key)
	if err == nil && resp != nil {
		if !resp.NotModified && len(resp.Text) > 0 {
			cp := cloneResponse(resp)
			g.full[urlKey] = cp
			g.done[key] = cp
		} else if resp.NotModified && (etag != "" || modified != "") {
			g.done[key] = cloneResponse(resp)
		}
	}
	call.resp, call.err = cloneResponse(resp), err
	close(call.done)
	g.mu.Unlock()
	return cloneResponse(resp), err
}
