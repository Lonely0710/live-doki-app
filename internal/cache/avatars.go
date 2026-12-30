package cache

import (
	"errors"
	"image/color"
	"time"

	"livedoki/internal/avatar"
	"livedoki/locales"
)

// AvatarVersion is the layout of the avatar cache. Bump it when the saved
// shape changes; older files are ignored rather than misread.
const AvatarVersion = 2 // 2: the Deezer lookup picks the best-known exact match

type avatarFile struct {
	Version int                     `json:"version"`
	SavedAt time.Time               `json:"saved_at"`
	Avatars map[string]cachedAvatar `json:"avatars"`
}

// cachedAvatar is one public picture and what is needed to revalidate it.
// ImageData holds compressed JPEG (opaque) or PNG (alpha) scaled to at most
// avatar.CacheMaxDim; Image keeps reading legacy PNG-only v2 caches.
type cachedAvatar struct {
	ArtistID      string     `json:"artist_id"`
	URL           string     `json:"url"`
	Source        string     `json:"source"`
	ImageData     []byte     `json:"image,omitempty"`
	Image         []byte     `json:"image_png,omitempty"`
	Color         color.RGBA `json:"color"`
	Share         float64    `json:"share"`
	Manual        bool       `json:"manual"`
	Alternate     color.RGBA `json:"alternate,omitempty"`
	RelativeScore float64    `json:"relative_score,omitempty"`
	ColorVersion  int        `json:"color_version,omitempty"`
	ETag          string     `json:"etag,omitempty"`
	LastModified  string     `json:"last_modified,omitempty"`
	Hash          string     `json:"hash,omitempty"`
	FetchedAt     time.Time  `json:"fetched_at"`
}

// LoadAvatars reads the public pictures saved by SaveAvatars. A missing file
// is not an error; a corrupt one is renamed to "<path>.corrupt".
func LoadAvatars(path string) (map[string]avatar.Avatar, error) {
	var f avatarFile
	ok, err := readSnapshot(path, locales.CacheKindAvatars(), &f)
	if err != nil {
		return nil, err
	}
	if !ok {
		return map[string]avatar.Avatar{}, nil
	}
	if f.Version != AvatarVersion {
		return nil, errors.New(locales.CacheVersionUnsupported(locales.CacheKindAvatars(), f.Version, AvatarVersion))
	}
	out := make(map[string]avatar.Avatar, len(f.Avatars))
	for id, c := range f.Avatars {
		raw := c.ImageData
		colorVer := c.ColorVersion
		if len(raw) == 0 {
			raw = c.Image
			// Legacy PNG-only entries should be migrated once to compact storage.
			colorVer = 0
		}
		if len(raw) == 0 {
			continue
		}
		img, err := avatar.DecodeFromCache(raw)
		if err != nil {
			continue // one unreadable picture must not throw the rest away
		}
		src := c.Source
		if src == "配置" { // i18n:ignore legacy persisted value
			src = avatar.SourceConfig
		}
		out[id] = avatar.Avatar{
			ArtistID: c.ArtistID, URL: c.URL, Source: src, Image: img,
			Color: c.Color, Share: c.Share, Manual: c.Manual,
			Alternate: c.Alternate, RelativeScore: c.RelativeScore, ColorVersion: colorVer,
			ETag: c.ETag, LastModified: c.LastModified, Hash: c.Hash, FetchedAt: c.FetchedAt,
		}
	}
	return out, nil
}

// SaveAvatars writes the public pictures to path atomically. Only pictures
// are saved, never user data or error text.
func SaveAvatars(path string, avatars map[string]avatar.Avatar) error {
	f := avatarFile{
		Version: AvatarVersion,
		SavedAt: time.Now(),
		Avatars: make(map[string]cachedAvatar, len(avatars)),
	}
	for id, a := range avatars {
		if a.Image == nil {
			continue
		}
		data, err := avatar.EncodeForCache(a.Image)
		if err != nil {
			continue
		}
		f.Avatars[id] = cachedAvatar{
			ArtistID: a.ArtistID, URL: a.URL, Source: a.Source, ImageData: data,
			Color: a.Color, Share: a.Share, Manual: a.Manual,
			Alternate: a.Alternate, RelativeScore: a.RelativeScore, ColorVersion: a.ColorVersion,
			ETag: a.ETag, LastModified: a.LastModified, Hash: a.Hash, FetchedAt: a.FetchedAt,
		}
	}
	return writeSnapshot(path, locales.CacheKindAvatars(), f)
}
