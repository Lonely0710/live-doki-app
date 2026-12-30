package views

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/resources/brands"
)

// The marks of the services a source can come from, parsed once: a page
// that lists sources shows Sony Music's mark for its artist API, instead
// of saying "Sony Music" in the source's name.
var (
	brandMu   sync.Mutex
	brandSVGs = map[string]*ui.SVG{}
)

// brandMark is the mark of the service a source's address belongs to; ok
// is false for an artist's own site.
func brandMark(c *ui.Context, rawURL string, size float32) (ui.Element, bool) {
	return brandMarkTinted(c, rawURL, size, ui.Color{})
}

// brandMarkTinted renders the service mark with an explicit foreground color
// when fg.A > 0 (e.g. off-white on the matte-obsidian sources stage).
func brandMarkTinted(c *ui.Context, rawURL string, size float32, fg ui.Color) (ui.Element, bool) {
	b, ok := brands.For(rawURL)
	if !ok {
		return ui.Element{}, false
	}
	brandMu.Lock()
	svg := brandSVGs[b.Name]
	if svg == nil {
		svg = ui.MustParseSVG(b.SVG)
		brandSVGs[b.Name] = svg
	}
	brandMu.Unlock()
	if b.Name == brands.Sony.Name {
		col := fg
		if col.A == 0 {
			col = theme.InkCharcoal
		}
		return ui.Box(c).Size(size, size).Shrink(0).TextColor(col).Role(ui.RoleImage).Label(b.Name).Tooltip(b.Name).Children(func() {
			ui.Icon(c, svg).Size(size, size)
		}), true
	}
	return ui.Box(c).Size(size, size).Shrink(0).Role(ui.RoleImage).Label(b.Name).Tooltip(b.Name).Children(func() {
		im := ui.Image(c, svg).Size(size, size)
		if fg.A > 0 {
			im.TextColor(fg)
		}
	}), true
}

// sourceMark is a source's icon: the service's mark when it has one, the
// kind's icon otherwise. The kind stays in the tooltip.
func sourceMark(c *ui.Context, src domain.SourceConfig, size float32) ui.Element {
	return sourceMarkTinted(c, src, size, ui.Color{})
}

// sourceMarkTinted is sourceMark with an explicit foreground color when fg.A > 0.
func sourceMarkTinted(c *ui.Context, src domain.SourceConfig, size float32, fg ui.Color) ui.Element {
	if mark, ok := brandMarkTinted(c, src.URL, size, fg); ok {
		return mark // the service, named in words only in the tooltip
	}
	col := fg
	if col.A == 0 {
		col = theme.TextSecondary
	}
	return icons.Draw(c, sourceKindIcon(src.Kind), size, col).Tooltip(kindLabel(src.Kind))
}
