package avatar

import (
	"image"
	"image/color"
	"maps"
	"testing"

	"livedoki/internal/domain"
)

func TestPaletteResolvesOnlyCollisions(t *testing.T) {
	blue := color.RGBA{50, 100, 180, 255}
	red := color.RGBA{180, 55, 60, 255}
	img := image.NewRGBA(image.Rect(0, 0, 96, 96))
	fill(img, img.Bounds(), blue)
	fill(img, image.Rect(0, 0, 20, 96), red)
	store := NewStore()
	store.Restore(map[string]Avatar{"photo": {Image: img}, "fixed": {Image: img}})
	photo := domain.Artist{ID: "photo", Followed: true}
	fixed := domain.Artist{ID: "fixed", Followed: true, Color: "#3264B4"}
	got := store.Palette([]domain.Artist{photo, fixed})
	if got["fixed"] != blue || got["photo"] != red {
		t.Fatalf("expected manual blue and secondary red, got %v", got)
	}
	if !maps.Equal(got, store.Palette([]domain.Artist{fixed, photo})) {
		t.Error("palette depends on artist order")
	}
	if store.Palette([]domain.Artist{photo})["photo"] != blue {
		t.Error("removed artist still affects palette or primary was overwritten")
	}
	fixed.Color = ""
	got = store.Palette([]domain.Artist{photo, fixed})
	if got["fixed"] == got["photo"] || !maps.Equal(got, store.Palette([]domain.Artist{fixed, photo})) {
		t.Errorf("two automatic colors must resolve consistently: %v", got)
	}
}

func TestPaletteRejectsWeakAlternates(t *testing.T) {
	blue := color.RGBA{50, 100, 180, 255}
	for _, accent := range []color.RGBA{{99, 99, 99, 255}, {55, 110, 180, 255}, {200, 50, 50, 255}} {
		img := image.NewRGBA(image.Rect(0, 0, 96, 96))
		fill(img, img.Bounds(), blue)
		width := 25
		if accent.R == 200 {
			width = 1
		}
		fill(img, image.Rect(0, 0, width, 96), accent)
		if _, _, _, score := extractHues(img); score != 0 {
			t.Errorf("unreliable secondary %v scored %v", accent, score)
		}
	}
	mono := domain.Artist{ID: "mono", Name: "Mono", Followed: true}
	img := image.NewGray(image.Rect(0, 0, 10, 10))
	store := NewStore()
	store.Restore(map[string]Avatar{"mono": {Image: img}})
	want := Avatar{Image: img}.ThemeColor(mono.Name)
	if got := store.Palette([]domain.Artist{mono})[mono.ID]; got != want {
		t.Errorf("monochrome changed fallback to %v, want %v", got, want)
	}
}
