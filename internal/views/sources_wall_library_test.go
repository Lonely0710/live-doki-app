package views

import (
	"fmt"
	"image"
	"testing"
	"time"

	"livedoki/internal/avatar"
	"livedoki/internal/wallart"
)

func TestSourceWallLibraryMix(t *testing.T) {
	app := newWallTestApp(t)
	artists := app.stageData().artists
	for _, sa := range artists {
		for i := 0; i < wallart.MaxAlbums+wallart.MaxPosters; i++ {
			art := app.wallArt[sa.artistID]
			art.album = i < wallart.MaxAlbums
			art.url = fmt.Sprintf("https://art.test/%s/%d", sa.artistID, i)
			app.wallLibrary[sa.artistID] = append(app.wallLibrary[sa.artistID], art)
		}
	}
	// The portrait can also appear in a provider's discography.
	app.wallLibrary["Amber"] = append(app.wallLibrary["Amber"], app.wallArt["Amber"])
	var initial string
	different := false
	for range 12 {
		covers := app.wallCovers(artists, 0)
		if len(covers) != 40 || covers[0].name != "Amber" || !covers[0].focused {
			t.Fatal("bad focal artist or selection size")
		}
		seen := map[string]bool{}
		var albums, posters int
		var order string
		for _, c := range covers {
			if seen[c.url] {
				t.Fatalf("duplicate %s", c.url)
			}
			seen[c.url] = true
			order += c.url
			if c.album {
				albums++
			} else if c.name == "" {
				posters++
			}
		}
		if albums != 20 || posters != 16 {
			t.Fatalf("got %d albums and %d posters", albums, posters)
		}
		if initial == "" {
			initial = order
		} else if initial != order {
			different = true
		}
	}
	if !different {
		t.Fatal("the same order was used for all 12 entrances")
	}
}

func TestSourceWallLibraryRestoration(t *testing.T) {
	app := newWallTestApp(t)
	data, err := avatar.EncodeForCache(image.NewRGBA(image.Rect(0, 0, 200, 200)))
	if err != nil {
		t.Fatal(err)
	}
	pic := wallart.Picture{Candidate: wallart.Candidate{URL: "https://art.test/cover"}, Data: data}
	input := wallart.Collection{CheckedAt: time.Now(), Albums: []wallart.Picture{{Data: []byte("broken")}, pic}}
	repaired := app.prepareWallArt(t.Context(), "Amber", input)
	if len(app.wallLibrary) != 0 {
		t.Fatal("eager image decode on cache restoration")
	}
	app.requestWallBatch()
	if !repaired.CheckedAt.IsZero() || len(repaired.Albums) != 1 || len(app.wallLibrary["Amber"]) != 1 || len(input.Albums[0].Data) != 6 {
		t.Fatal("repair affected other artwork or mutated its input")
	}
	delete(app.wallArt, "Amber")
	lead := app.wallCovers(app.stageData().artists, 0)[0]
	if lead.url != pic.URL || !lead.focused || !lead.album || lead.bmp != app.firstSleeve("Amber").bmp {
		t.Fatal("missing portrait did not fall back to the cached album")
	}
}

func TestSourceWallArtistSpacing(t *testing.T) {
	items := []wallCover{{artist: "lead"}, {artist: "same column"}, {artist: "new"}}
	placed := make([]wallCover, 39)
	placed[0], placed[32] = items[0], items[1]
	if nextWallCover(items, placed, 42) != 2 {
		t.Fatal("a nearby portrait was repeated across a row or the loop seam")
	}
	if nextWallCover(items[:2], placed, 42) != 1 {
		t.Fatal("small pools should prefer the largest available gap")
	}
}
