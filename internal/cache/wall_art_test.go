package cache

import (
	"bytes"
	"livedoki/internal/wallart"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWallArtCache(t *testing.T) {
	p := filepath.Join(t.TempDir(), "wall-art.json")
	library, err := LoadWallArt(p)
	if err != nil || library == nil || len(library) > 0 {
		t.Fatal("missing cache should be empty")
	}
	pic := wallart.Picture{Candidate: wallart.Candidate{URL: "https://example.com/sleeve.jpg", Page: "https://example.com/album"}, Data: []byte("picture")}
	now := time.Now()
	library["artist"] = wallart.Collection{CheckedAt: now, Albums: []wallart.Picture{pic}, Retry: true}
	if err := SaveWallArt(p, library); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadWallArt(p)
	c := loaded["artist"]
	if err != nil || !now.Equal(c.CheckedAt) || !c.Retry || len(c.Albums) != 1 || c.Albums[0].Candidate != pic.Candidate || !bytes.Equal(c.Albums[0].Data, pic.Data) {
		t.Fatalf("invalid cache: %+v %v", c, err)
	}
	for _, bad := range []string{`{"version":999}`, `{broken`} {
		if err := os.WriteFile(p, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadWallArt(p); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	if _, err := os.Stat(p + ".corrupt"); err != nil {
		t.Fatal(err)
	}
}
