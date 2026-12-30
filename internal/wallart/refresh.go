package wallart

import (
	"bytes"
	"context"
	"errors"
	"image"
	"time"

	"livedoki/internal/avatar"
	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

type Target struct {
	Artist domain.Artist
	Pages  []string
}

// Refresh changes library only on the calling goroutine. Downloads are
// bounded across artists and serialized per host by the shared fetcher.
// The callback can checkpoint a partially completed library after any artist.
func Refresh(ctx context.Context, get sources.Getter, targets []Target, library map[string]Collection, now time.Time, updated func(string, error)) {
	type job struct {
		target Target
		old    Collection
	}
	type result struct {
		id         string
		collection Collection
		err        error
	}
	jobs := make(chan job, len(targets))
	for _, t := range targets {
		old := library[avatar.ArtistID(t.Artist)]
		ttl := 7 * 24 * time.Hour
		if old.Retry {
			ttl = 24 * time.Hour
		}
		if age := now.Sub(old.CheckedAt); old.CheckedAt.IsZero() || age < 0 || age >= ttl {
			jobs <- job{t, old}
		}
	}
	close(jobs)
	n := len(jobs)
	results := make(chan result)
	for range min(4, n) {
		go func() {
			for j := range jobs {
				var r result
				if ctx.Err() == nil {
					r.id = avatar.ArtistID(j.target.Artist)
					r.collection, r.err = collect(ctx, Getter{get}, j.target, j.old, now)
				}
				results <- r
			}
		}()
	}
	for range n {
		r := <-results
		if r.id == "" || ctx.Err() != nil {
			continue
		}
		library[r.id] = r.collection
		updated(r.id, r.err)
	}
}

func collect(ctx context.Context, get Getter, t Target, old Collection, now time.Time) (Collection, error) {
	c := Collection{CheckedAt: now}
	albumCtx, cancelAlbums := context.WithTimeout(ctx, 2*time.Minute)
	albums, albumErr := AlbumCandidates(albumCtx, get, t.Artist)
	var sleeveErr, imageErr error
	c.Albums, sleeveErr = download(albumCtx, get, albums, old.Albums, MaxAlbums, true)
	cancelAlbums()
	posterCtx, cancelPosters := context.WithTimeout(ctx, 2*time.Minute)
	defer cancelPosters()
	var posterErr error
	if AllowsTourArt(t.Artist.Name) {
		var posters []Candidate
		posters, posterErr = PosterCandidates(posterCtx, get, t.Artist, t.Pages)
		posters = append(posters, tourArchive[catalogHost(t.Artist)]...)
		c.Posters, imageErr = download(posterCtx, get, posters, old.Posters, MaxPosters, false)
	}
	// An empty public catalogue is not a failure. Avoid daily requests to
	// sites that only publish a text schedule.
	err := errors.Join(albumErr, posterErr, sleeveErr, imageErr)
	// A single oversized alternative need not trigger daily retries if
	// the artist already has a selection of good pictures.
	c.Retry = albumErr != nil || posterErr != nil || (sleeveErr != nil && len(c.Albums) < 2) || (imageErr != nil && len(c.Posters) < 2)
	return c, err
}

// Prefer new releases while keeping good cached entries on empty, failed or
// partial fetches. Identical thumbnails can appear under multiple CDNs.
func download(ctx context.Context, get Getter, candidates []Candidate, previous []Picture, limit int, album bool) ([]Picture, error) {
	var lastErr error
	existing := make(map[string]Picture, len(previous))
	for _, p := range previous {
		existing[p.URL] = p
	}
	pictures := make([]Picture, 0, limit)
	// A restored group was already deduplicated. Only compare pixels when
	// a new candidate competes with another image, once per URL per pass.
	samples := make(map[string][]byte)
	sample := func(pic Picture) []byte {
		if data, ok := samples[pic.URL]; ok {
			return data
		}
		data := previewPixels(pic)
		samples[pic.URL] = data
		return data
	}
	add := func(p Picture) {
		_, cached := existing[p.URL]
		for _, other := range pictures {
			if p.URL == other.URL || bytes.Equal(p.Data, other.Data) {
				return
			}
			if _, known := existing[other.URL]; cached && known {
				continue
			}
			if samePreview(sample(p), sample(other)) {
				return
			}
		}
		pictures = append(pictures, p)
	}
	tried := make(map[string]bool)
	for _, c := range candidates {
		if len(pictures) == limit || len(tried) >= limit+4 || ctx.Err() != nil {
			break
		}
		if tried[c.URL] || !publicLink(c.URL) {
			continue
		}
		tried[c.URL] = true
		if old, ok := existing[c.URL]; ok {
			add(old)
			continue
		}
		resp, err := get.GetArtwork(ctx, c.URL)
		if err != nil || resp == nil {
			lastErr = err
			continue
		}
		if data := thumbnail(resp.Body, album); len(data) > 0 {
			add(Picture{Candidate: c, Data: data})
		}
	}
	if len(pictures) == limit {
		lastErr = nil
	}
	for _, p := range previous {
		if len(pictures) == limit {
			break
		}
		add(p)
	}
	return pictures, lastErr
}

func thumbnail(raw []byte, album bool) []byte {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || !fits(cfg, 6500) || cfg.Width*cfg.Height > 20_000_000 || min(cfg.Width, cfg.Height) < 144 {
		return nil
	}
	w, h := cfg.Width, cfg.Height
	if album && min(w, h)*5 < max(w, h)*4 || !album && (w > 2*h || h > 2*w) {
		return nil
	}
	img, err := avatar.DecodeFromCache(raw)
	if err != nil {
		return nil
	}
	data, err := avatar.EncodeForCache(avatar.ResizeForCache(img, MaxSide))
	if err != nil {
		return nil
	}
	return data
}

// Hosts often publish the same poster at different resolutions or JPEG
// quality levels. Compare small, aspect-preserving previews per artist.
func previewPixels(pic Picture) []byte {
	img := pic.Decode()
	if img == nil {
		return nil
	}
	small := avatar.ResizeForCache(img, 16)
	if pixels, ok := small.(*image.NRGBA); ok {
		return pixels.Pix
	}
	return nil
}

func samePreview(a, b []byte) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	diff := 0
	for i, x := range a {
		d := int(x) - int(b[i])
		// Keep city variants with visibly different tour titles.
		if max(d, -d) > 16 {
			return false
		}
		diff += max(d, -d)
	}
	return diff < 2*len(a)
}
