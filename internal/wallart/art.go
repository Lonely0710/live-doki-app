// Package wallart collects public album sleeves and concert posters for the
// Sources entrance. Artists' profile photos remain in their own avatar store.
package wallart

import (
	"bytes"
	"context"
	"image"
	"net"
	"net/url"
	"strings"
	"time"

	"livedoki/internal/avatar"
	"livedoki/internal/sources"
)

const (
	MaxAlbums  = 5
	MaxPosters = 4
	MaxSide    = 320
)

// Candidate identifies a public artwork and the page it was found on.
type Candidate struct {
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
	Page  string `json:"page"`
}

type Picture struct {
	Candidate
	Data []byte `json:"image"`
}

type Collection struct {
	Albums    []Picture `json:"albums,omitempty"`
	Posters   []Picture `json:"posters,omitempty"`
	CheckedAt time.Time `json:"checked_at"`
	Retry     bool      `json:"retry,omitempty"`
}

// ValidHeader checks a disk entry without allocating a pixel buffer.
func (p Picture) ValidHeader() bool {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(p.Data))
	return err == nil && fits(cfg, MaxSide)
}

func (p Picture) Decode() image.Image {
	if !p.ValidHeader() {
		return nil
	}
	img, _ := avatar.DecodeFromCache(p.Data)
	return img
}

func fits(c image.Config, limit int) bool {
	return c.Width > 0 && c.Height > 0 && max(c.Width, c.Height) <= limit
}

// Only follow absolute public HTTP(S) links, never local files, credentials
// or literal addresses embedded in markup.
func publicLink(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	return strings.Contains(host, ".") && !strings.HasSuffix(host, ".local") &&
		!strings.HasSuffix(host, ".localhost") && net.ParseIP(host) == nil && u.Port() == ""
}

// The caller supplies a single robots-aware fetcher shared with live sync.
// Don't consume conditional responses belonging to an unrelated page reader.
type Getter struct{ sources.Getter }

func (g Getter) Get(ctx context.Context, raw string) (*sources.Response, error) {
	if !publicLink(raw) {
		return nil, &url.Error{Op: "GET", URL: raw, Err: url.InvalidHostError(raw)}
	}
	if f, ok := g.Getter.(interface {
		GetPage(context.Context, string, string, string) (*sources.Response, error)
	}); ok {
		return f.GetPage(ctx, raw, "", "")
	}
	return g.Getter.Get(ctx, raw)
}

func (g Getter) GetArtwork(ctx context.Context, raw string) (*sources.Response, error) {
	if f, ok := g.Getter.(interface {
		GetArtwork(context.Context, string) (*sources.Response, error)
	}); ok && publicLink(raw) {
		return f.GetArtwork(ctx, raw)
	}
	return g.Get(ctx, raw)
}
