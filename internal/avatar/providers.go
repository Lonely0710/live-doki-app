package avatar

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/sources"
	"livedoki/locales"
)

// Getters are what Fetch reads through.
type Getters struct {
	// Lookup is Deezer's artist search: a real artist photo when it has
	// one. nil skips it.
	Lookup sources.Getter
	// QQ is QQ Music's search, which has Japanese artists' photos and
	// answers from the mainland, where Deezer's API does not. nil skips it.
	QQ sources.Getter
	// Albums is Apple's iTunes search, whose covers stand in for a photo.
	// nil skips it.
	Albums   sources.Getter
	Pictures sources.Getter // picture downloads
}

// catalog is one place a picture may come from: what to ask, how, and what
// this pass has learned about reaching it.
type catalog struct {
	name string
	get  sources.Getter
	find func(context.Context, sources.Getter, domain.Artist) (string, bool, error)
	down *bool // set once the pass found this one unreachable; nil: never mark
}

// lookupState is what one pass learns about the catalogs: once one has
// failed to answer at all (a network that cannot reach it, as from the
// mainland), the rest of the pass skips it instead of spending a request
// and a retry on every artist.
type lookupState struct {
	deezerDown bool
	qqDown     bool
}

// catalogs are the lookups to try, in the order the mode configured them.
func (g Getters) catalogs(state *lookupState) []catalog {
	var out []catalog
	if g.Lookup != nil {
		out = append(out, catalog{"Deezer", g.Lookup, deezer, &state.deezerDown})
	}
	if g.QQ != nil {
		out = append(out, catalog{"QQ", g.QQ, qqMusic, &state.qqDown})
	}
	if g.Albums != nil {
		out = append(out, catalog{"iTunes", g.Albums, albums, nil})
	}
	return out
}

// lookup finds a picture for the artist, trying the configured catalogs in
// order and taking the first hit: a real photo from Deezer or QQ Music, or
// else the cover of a release from iTunes. offline says none of them could
// be reached at all, which is a network's fault, not the artist's, and ends
// the pass.
func lookup(ctx context.Context, g Getters, ar domain.Artist, state *lookupState) (pic, source string, offline bool, err error) {
	cats := g.catalogs(state)
	if len(cats) == 0 {
		return "", "", false, errors.New(locales.AvatarOff())
	}
	var miss, unreachable error
	for _, c := range cats {
		if c.down != nil && *c.down {
			continue
		}
		got, down, err := c.find(ctx, c.get, ar)
		if err == nil {
			return got, c.name, false, nil
		}
		if down {
			if c.down != nil {
				*c.down = true
			}
			unreachable = err
			continue
		}
		if miss == nil {
			miss = err // the first catalog that did answer, and said no
		}
	}
	switch {
	case miss != nil:
		return "", "", false, miss
	case unreachable != nil:
		return "", "", true, unreachable
	default:
		// Everything was skipped as unreachable earlier in this pass.
		return "", "", true, errors.New(locales.AvatarAllUnreachable())
	}
}

type deezerArtist struct {
	Name          string `json:"name"`
	Fans          int    `json:"nb_fan"`
	PictureMedium string `json:"picture_medium"`
	PictureBig    string `json:"picture_big"`
	PictureXL     string `json:"picture_xl"`
}

// deezer looks the artist up by each of their names and returns the
// picture of the best-known artist whose name is exactly one of them.
// unreachable says the request never got an answer from Deezer (a blocked
// or offline network), which is not the artist's fault and stops the pass.
func deezer(ctx context.Context, get sources.Getter, ar domain.Artist) (pic string, unreachable bool, err error) {
	keys := map[string]bool{}
	names := append([]string{ar.Name}, ar.Aliases...)
	for _, n := range names {
		keys[normalize.Key(n)] = true
	}
	var best *deezerArtist
	for i, n := range names {
		if i == 6 {
			break // a sanity cap; configurations have far fewer aliases
		}
		resp, err := get.Get(ctx, "https://api.deezer.com/search/artist?limit=10&q="+url.QueryEscape(n))
		if err != nil {
			return "", true, errors.New(locales.AvatarLookupFailed(err.Error()))
		}
		var res struct {
			Data []deezerArtist `json:"data"`
		}
		if err := json.Unmarshal([]byte(resp.Text), &res); err != nil {
			return "", false, errors.New(locales.AvatarLookupParseFailed(err.Error()))
		}
		for j := range res.Data {
			d := &res.Data[j]
			hasPic := d.PictureXL != "" || d.PictureBig != "" || d.PictureMedium != ""
			if keys[normalize.Key(d.Name)] && hasPic && (best == nil || d.Fans > best.Fans) {
				best = d
			}
		}
		if best != nil && best.Fans >= 1000 {
			break // a well-known match: no need to spend more rate-limited queries
		}
	}
	if best == nil {
		return "", false, errors.New(locales.AvatarNotFound(SourceDeezer))
	}
	if best.PictureXL != "" {
		return best.PictureXL, false, nil // 1000 px: Retina stage hero & avatars
	}
	if best.PictureBig != "" {
		return best.PictureBig, false, nil // 500 px fallback
	}
	return best.PictureMedium, false, nil
}

// qqArtist is one singer of QQ Music's search answer: the name to match
// and the identifier their picture's address is built from.
type qqArtist struct {
	Name string `json:"name"`
	Mid  string `json:"mid"`
}

// qqPhoto is where QQ Music keeps a singer's picture, given their mid:
// 1200 px supports Retina hero framing on the Sources stage as well as avatars.
const qqPhoto = "https://y.gtimg.cn/music/photo_new/T001R1200x1200M000"

// qqMusic looks the artist up in QQ Music, Tencent's public search endpoint
// (no account, no key), and returns their photo. It is the catalog with
// Japanese artists' photos that answers from the mainland, where Deezer's
// API does not. unreachable says QQ Music did not answer at all.
func qqMusic(ctx context.Context, get sources.Getter, ar domain.Artist) (pic string, unreachable bool, err error) {
	keys := map[string]bool{}
	names := append([]string{ar.Name}, ar.Aliases...)
	for _, n := range names {
		keys[normalize.Key(n)] = true
	}
	if len(names) > 4 {
		names = names[:4] // a sanity cap; configurations have far fewer aliases
	}
	for _, n := range names {
		resp, err := get.Get(ctx, "https://c.y.qq.com/splcloud/fcgi-bin/smartbox_new.fcg?format=json&key="+url.QueryEscape(n))
		if err != nil {
			return "", true, errors.New(locales.AvatarLookupFailed(err.Error()))
		}
		var res struct {
			Data struct {
				Singer struct {
					Items []qqArtist `json:"itemlist"`
				} `json:"singer"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(resp.Text), &res); err != nil {
			return "", false, errors.New(locales.AvatarLookupParseFailed(err.Error()))
		}
		for _, a := range res.Data.Singer.Items {
			if a.Mid != "" && keys[normalize.Key(a.Name)] {
				return qqPhoto + a.Mid + ".jpg", false, nil
			}
		}
	}
	return "", false, errors.New(locales.AvatarNotFound(locales.AvatarProviderQq()))
}

// itunesAlbum is one row of Apple's search answer: who released it, what
// it is, and the cover, which stands in for a photo of the artist.
type itunesAlbum struct {
	Artist     string `json:"artistName"`
	Collection string `json:"collectionName"`
	Kind       string `json:"collectionType"`
	Tracks     int    `json:"trackCount"`
	Artwork    string `json:"artworkUrl100"`
}

// artSize is the size token of an Apple artwork URL ("…/100x100bb.jpg").
var artSize = regexp.MustCompile(`/\d+x\d+[a-z]*\.(jpe?g|png|webp)$`)

// albums looks the artist up in the iTunes catalog and returns the cover of
// one of their releases. Apple answers from the mainland, where Deezer's
// API does not, so this is what keeps avatars working without a proxy.
// unreachable reports that Apple did not answer at all.
func albums(ctx context.Context, get sources.Getter, ar domain.Artist) (pic string, unreachable bool, err error) {
	keys := map[string]bool{}
	names := append([]string{ar.Name}, ar.Aliases...)
	for _, n := range names {
		keys[normalize.Key(n)] = true
	}
	if len(names) > 4 {
		names = names[:4] // a sanity cap; configurations have far fewer aliases
	}
	for _, n := range names {
		pic, ok, err := itunesSearch(ctx, get, n, "jp", keys)
		if err != nil {
			return "", true, err
		}
		if ok {
			return pic, false, nil
		}
	}
	// Not in Japan's storefront: ask the default one, once.
	if pic, ok, err := itunesSearch(ctx, get, ar.Name, "", keys); err != nil {
		return "", true, err
	} else if ok {
		return pic, false, nil
	}
	return "", false, errors.New(locales.AvatarNotFound(SourceITunes))
}

// itunesSearch asks one storefront for albums of term, and returns the
// cover of the best match among the rows whose artist is one of keys.
func itunesSearch(ctx context.Context, get sources.Getter, term, country string, keys map[string]bool) (string, bool, error) {
	raw := "https://itunes.apple.com/search?entity=album&limit=25&term=" + url.QueryEscape(term)
	if country != "" {
		raw += "&country=" + country
	}
	resp, err := get.Get(ctx, raw)
	if err != nil {
		return "", false, errors.New(locales.AvatarLookupFailed(err.Error()))
	}
	var res struct {
		Results []itunesAlbum `json:"results"`
	}
	if err := json.Unmarshal([]byte(resp.Text), &res); err != nil {
		return "", false, errors.New(locales.AvatarLookupParseFailed(err.Error()))
	}
	best := -1
	for i, a := range res.Results {
		if a.Artwork == "" || !keys[normalize.Key(a.Artist)] {
			continue
		}
		if best < 0 || betterCover(a, res.Results[best]) {
			best = i
		}
	}
	if best < 0 {
		return "", false, nil
	}
	return coverHD(res.Results[best].Artwork), true, nil
}

// betterCover prefers a full album to a single, and the longer release
// between two of a kind: its cover says more about the artist than a
// single's does.
func betterCover(a, b itunesAlbum) bool {
	albumA, albumB := a.Kind == "Album", b.Kind == "Album"
	if albumA != albumB {
		return albumA
	}
	return a.Tracks > b.Tracks
}

// coverHD asks Apple's image service for the same cover at 1200 px for
// crisp Retina display in both avatars and the Sources artist stage.
func coverHD(raw string) string {
	if artSize.MatchString(raw) {
		return artSize.ReplaceAllString(raw, "/1200x1200bb.$1")
	}
	return raw
}

// upgradeImageURL rewrites legacy low-resolution catalog URLs to HD endpoints
// so cached thumbnails automatically upgrade during revalidation.
func upgradeImageURL(raw, source string) string {
	switch source {
	case SourceQQ:
		for _, old := range []string{"T001R300x300M000", "T001R500x500M000", "T001R800x800M000"} {
			if strings.Contains(raw, old) {
				return strings.Replace(raw, old, "T001R1200x1200M000", 1)
			}
		}
	case SourceITunes:
		if artSize.MatchString(raw) {
			return coverHD(raw)
		}
	case SourceDeezer:
		for _, old := range []string{"250x250-", "500x500-"} {
			if strings.Contains(raw, old) {
				return strings.Replace(raw, old, "1000x1000-", 1)
			}
		}
	}
	return raw
}
