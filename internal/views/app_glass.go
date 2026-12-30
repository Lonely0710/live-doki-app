package views

import (
	"math"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/nativeglass"
	"livedoki/internal/theme"
)

// AttachGlassHost connects a native macOS glass host after window creation.
func (a *App) AttachGlassHost(available, reduceTransparency bool, sync func([]nativeglass.Surface), invalidate func()) {
	a.nativeGlass = available
	a.reduceTransparency = reduceTransparency
	a.syncGlass = sync
	a.invalidate = invalidate
	a.glassSettle = 2
	a.glassMissingRetries = 2
}

// SetReduceTransparency updates whether translucent glass materials are
// replaced by opaque solid surfaces.
func (a *App) SetReduceTransparency(on bool) {
	if a.reduceTransparency == on {
		return
	}
	a.reduceTransparency = on
	a.glassSettle = 2
	a.glassMissingRetries = 2
}

// SetMaterialMode switches between Liquid Glass ("glass" / "") and Warm Paper
// ("paper") modes live.
func (a *App) SetMaterialMode(mode string) {
	switch mode {
	case config.MaterialAuto, config.MaterialGlass, config.MaterialPaper:
	default:
		mode = config.MaterialAuto
	}
	if a.materialPref == mode {
		return
	}
	a.materialPref = mode
	a.glassSettle = 2
	a.glassMissingRetries = 2
	if a.opt.SetMaterial != nil {
		a.opt.SetMaterial(mode)
	}
}

func (a *App) wantsPaper() bool {
	return a.reduceTransparency || a.materialPref == config.MaterialPaper
}

func (a *App) usesGlassVisual() bool {
	return !a.wantsPaper()
}

func (a *App) usesNativeGlass() bool {
	return a.nativeGlass && !a.wantsPaper()
}

// sidebarTopDrop lowers the expanded sidebar card flush with the content
// sheet top so the macOS traffic lights sit cleanly above it.
func sidebarTopDrop() float32 {
	return float32(theme.CapsuleH + theme.PaneGap)
}

// toolbarLeftPad clears the macOS traffic lights when the sidebar is collapsed.
func toolbarLeftPad(barLeft, colLeft float32) float32 {
	const base = float32(4)
	if barLeft <= 0 {
		return base
	}
	if need := barLeft + 16 - colLeft; need > base {
		return need
	}
	return base
}

func (a *App) syncNativeGlass(c *ui.Context, sideW float32) {
	if !a.nativeGlass || a.syncGlass == nil {
		return
	}
	visible := !a.wantsPaper()
	navRect := a.glassNav.Bounds(c)
	dlRect := a.glassDeadlines.Bounds(c)
	searchRect := a.glassSearch.Bounds(c)
	actionsRect := a.glassActions.Bounds(c)
	artistsSheetRect := a.glassArtistsSheet.Bounds(c)
	surfaces := []nativeglass.Surface{
		{Key: "sidebar", Rect: a.glassSidebar.Bounds(c), Radius: theme.PaneRadius, Tint: ui.Transparent, Visible: visible && sideW > 0.5},
		{Key: "toolbar-nav", Rect: navRect, Radius: navRect.H / 2, Tint: ui.Transparent, Visible: visible && a.navBuilt},
		{Key: "toolbar-deadlines", Rect: dlRect, Radius: dlRect.H / 2, Tint: ui.Transparent, Visible: visible && a.deadlinesPillBuilt},
		{Key: "toolbar-search", Rect: searchRect, Radius: searchRect.H / 2, Tint: ui.Transparent, Visible: visible && a.searchBuilt},
		{Key: "toolbar-actions", Rect: actionsRect, Radius: actionsRect.H / 2, Tint: ui.Transparent, Visible: visible && a.actionsBuilt},
		{Key: "artists-sheet", Rect: artistsSheetRect, Radius: theme.SheetRadius, Tint: ui.Transparent, Visible: visible && a.artistsSheetBuilt},
	}
	a.syncGlass(surfaces)
	if !a.usesNativeGlass() || a.invalidate == nil {
		return
	}
	winW, winH := c.Size()
	state := [6]float32{winW, winH, sideW, float32(a.section), b2f(a.wantsPaper()), b2f(a.artistsSheetBuilt)}
	changed := state != a.lastGlassState || glassSurfacesChanged(a.lastGlassSurfaces, surfaces)
	if changed {
		a.lastGlassState = state
		a.lastGlassSurfaces = append(a.lastGlassSurfaces[:0], surfaces...)
		a.glassSettle = 2
		a.glassMissingRetries = 2
	}
	missing := false
	for _, s := range surfaces {
		if s.Visible && (s.Rect.W < 1 || s.Rect.H < 1) {
			missing = true
			break
		}
	}
	if missing && a.glassMissingRetries > 0 {
		a.glassMissingRetries--
		a.glassSettle = max(a.glassSettle, 1)
	}
	if a.glassSettle > 0 {
		a.glassSettle--
		a.invalidate()
	}
}

func glassSurfacesChanged(prev, cur []nativeglass.Surface) bool {
	if len(prev) != len(cur) {
		return true
	}
	for i := range cur {
		a, b := prev[i], cur[i]
		if a.Key != b.Key || a.Visible != b.Visible {
			return true
		}
		if !a.Visible {
			continue
		}
		if math.Abs(float64(a.Rect.X-b.Rect.X)) > 0.5 ||
			math.Abs(float64(a.Rect.Y-b.Rect.Y)) > 0.5 ||
			math.Abs(float64(a.Rect.W-b.Rect.W)) > 0.5 ||
			math.Abs(float64(a.Rect.H-b.Rect.H)) > 0.5 ||
			math.Abs(float64(a.Radius-b.Radius)) > 0.5 {
			return true
		}
	}
	return false
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
