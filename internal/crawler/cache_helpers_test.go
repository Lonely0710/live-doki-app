package crawler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"livedoki/internal/sources"
)

func TestRobotsCacheExportAndRestore(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	f := NewFetcher()
	hs := f.host("example.com")
	hs.robots = &robots{allow: []string{"/news/"}, disallow: []string{"/private/"}}
	hs.robotsAt = now.Add(-2 * time.Hour)

	unavail := f.host("down.example")
	unavail.robots = &robots{disallow: []string{"/"}, unavailable: true}
	unavail.robotsAt = now.Add(-1 * time.Minute)

	stale := f.host("old.example")
	stale.robots = &robots{disallow: []string{"/admin"}}
	stale.robotsAt = now.Add(-25 * time.Hour)

	exported := f.ExportRobots(now)
	if len(exported) != 1 {
		t.Fatalf("exported = %d hosts (%+v), want 1", len(exported), exported)
	}
	if _, ok := exported["example.com"]; !ok {
		t.Fatalf("missing example.com in %+v", exported)
	}

	f2 := NewFetcher()
	f2.RestoreRobots(exported, now)
	got := f2.host("example.com")
	if got.robots == nil || got.robots.allowed("/private/x") || !got.robots.allowed("/news/1") {
		t.Fatalf("restored rules wrong: %+v", got.robots)
	}
}

func TestRobotsCacheConcurrentExportAndFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
		default:
			_, _ = w.Write([]byte("ok"))
		}
	}))
	defer srv.Close()

	f := NewFetcher()
	f.Client = srv.Client()
	f.Delay = time.Millisecond

	var wg sync.WaitGroup
	// Concurrent fetches triggering robots.txt loads and reads.
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 6 {
				if _, err := f.Get(context.Background(), srv.URL+"/page"); err != nil {
					t.Errorf("Get failed: %v", err)
				}
			}
		}()
	}
	// Concurrent exports and restores racing with fetch robots updates.
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				exported := f.ExportRobots(time.Now())
				if len(exported) > 0 {
					f.RestoreRobots(exported, time.Now())
				}
				time.Sleep(time.Millisecond)
			}
		}()
	}
	wg.Wait()
}

type fakeRunBase struct {
	calls atomic.Int32
	delay time.Duration
	fn    func(u, etag, mod string) (*sources.Response, error)
}

func (f *fakeRunBase) Get(_ context.Context, u string) (*sources.Response, error) {
	f.calls.Add(1)
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	if f.fn != nil {
		return f.fn(u, "", "")
	}
	return &sources.Response{URL: u, Status: 200, Text: "ok:" + u}, nil
}

func (f *fakeRunBase) GetPage(ctx context.Context, u, etag, mod string) (*sources.Response, error) {
	if etag != "" || mod != "" {
		f.calls.Add(1)
		if f.delay > 0 {
			time.Sleep(f.delay)
		}
		if f.fn != nil {
			return f.fn(u, etag, mod)
		}
		return &sources.Response{URL: u, Status: 200, Text: "cond:" + u}, nil
	}
	return f.Get(ctx, u)
}

func TestRunGetterDeduplicatesConcurrentAndRepeat(t *testing.T) {
	base := &fakeRunBase{delay: 20 * time.Millisecond}
	rg := newRunGetter(base)

	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := rg.GetWebsitePage(context.Background(), "https://example.com/feature/tour2027", "", "", 0)
			if err != nil || r.Text != "ok:https://example.com/feature/tour2027" {
				t.Errorf("got %+v, %v", r, err)
			}
		}()
	}
	wg.Wait()
	if base.calls.Load() != 1 {
		t.Fatalf("concurrent calls hit base %d times, want 1", base.calls.Load())
	}
	// Repeat call reuses cached response.
	r2, err := rg.Get(context.Background(), "https://example.com/feature/tour2027/")
	if err != nil || r2.Text != "ok:https://example.com/feature/tour2027" {
		t.Fatalf("repeat got %+v, %v", r2, err)
	}
	if base.calls.Load() != 1 {
		t.Fatalf("repeat call hit base %d times, want 1", base.calls.Load())
	}
	// Conditional request on a URL with a fresh full 200 OK body reuses that body.
	r3, err := rg.GetPage(context.Background(), "https://example.com/feature/tour2027", `"v1"`, "")
	if err != nil || r3.NotModified || r3.Text != "ok:https://example.com/feature/tour2027" {
		t.Fatalf("conditional reuse got %+v, %v", r3, err)
	}
	if base.calls.Load() != 1 {
		t.Fatalf("conditional call reused full body, hit base %d times, want 1", base.calls.Load())
	}
}

func TestRunGetterConditionalRequests(t *testing.T) {
	const target = "https://example.com/feature/tour2028"
	base := &fakeRunBase{
		delay: 15 * time.Millisecond,
		fn: func(u, etag, mod string) (*sources.Response, error) {
			if etag == `"v1"` {
				return &sources.Response{URL: u, Status: 304, NotModified: true, ETag: etag}, nil
			}
			return &sources.Response{URL: u, Status: 200, Text: "fresh:" + etag}, nil
		},
	}
	rg := newRunGetter(base)

	// Concurrent conditional calls with the same validator hit base once and all get 304.
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := rg.GetWebsitePage(context.Background(), target, `"v1"`, "", 0)
			if err != nil || !r.NotModified {
				t.Errorf("got %+v, %v, want NotModified", r, err)
			}
		}()
	}
	wg.Wait()
	if base.calls.Load() != 1 {
		t.Fatalf("concurrent 304 calls hit base %d times, want 1", base.calls.Load())
	}
	// Repeated call with matching validator reuses 304.
	r, err := rg.GetPage(context.Background(), target+"/", `"v1"`, "")
	if err != nil || !r.NotModified {
		t.Fatalf("repeat 304 got %+v, %v", r, err)
	}
	if base.calls.Load() != 1 {
		t.Fatalf("repeat 304 hit base %d times, want 1", base.calls.Load())
	}
	// Different validator must NOT receive cached 304.
	r2, err := rg.GetPage(context.Background(), target, `"v2"`, "")
	if err != nil || r2.NotModified || r2.Text != `fresh:"v2"` {
		t.Fatalf("different validator got %+v, %v", r2, err)
	}
	if base.calls.Load() != 2 {
		t.Fatalf("different validator hit base %d times, want 2", base.calls.Load())
	}
	// Now that a fresh 200 body exists, unconditional and v1 callers reuse it.
	r3, err := rg.Get(context.Background(), target)
	if err != nil || r3.NotModified || r3.Text != `fresh:"v2"` {
		t.Fatalf("unconditional after fresh got %+v, %v", r3, err)
	}
	r4, err := rg.GetPage(context.Background(), target, `"v1"`, "")
	if err != nil || r4.NotModified || r4.Text != `fresh:"v2"` {
		t.Fatalf("v1 after fresh got %+v, %v", r4, err)
	}
	if base.calls.Load() != 2 {
		t.Fatalf("post-fresh reuse hit base %d times, want 2", base.calls.Load())
	}
}

func TestParseMaxAge(t *testing.T) {
	if got := parseMaxAge("public, max-age=600"); got != 10*time.Minute {
		t.Fatalf("parseMaxAge = %v, want 10m", got)
	}
	if got := parseMaxAge("no-cache, max-age=0"); got != 0 {
		t.Fatalf("parseMaxAge(0) = %v, want 0", got)
	}
	if got := parseMaxAge("max-age=99999"); got != time.Hour {
		t.Fatalf("parseMaxAge(huge) = %v, want 1h cap", got)
	}
}
