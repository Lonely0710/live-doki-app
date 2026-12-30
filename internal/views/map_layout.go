package views

import (
	"math"
	"sort"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/geo"
)

// The map page: Japan's prefectures shaded by how many Live shows they
// hold, a marker with the count at each capital, and the inspector on the
// right listing the chosen prefecture's shows. It reads the snapshot
// only, as every page does; the outlines are embedded (package geo).

// mapUnknown is the inspector's list of the shows whose prefecture is not
// announced: they are counted, never placed on a guess.
const mapUnknown = "\x00unknown"

// Keep the same order as search and filters, with an independent selection.
const (
	MapUpcoming = ScopeUpcoming
	MapAll      = ScopeAll
	MapPast     = ScopePast
)

const (
	mapMinZoom = 1
	mapMaxZoom = 8
)

type markersCacheKey struct {
	statsGen uint64
	cam      [5]float32
}

// mapView is the map's camera and what it drew last; it holds no
// ui.Element, only numbers and paths in DIPs.
type mapView struct {
	zoom      float32
	center    geo.Point // the map point at the box's center
	centred   bool      // center was set (the zero value centers the map)
	smoothCam bool      // true after UI zoom/reset buttons so the camera springs smoothly
	visZoom   float32   // interpolated zoom drawn on screen
	visCenter geo.Point // interpolated center drawn on screen
	box       ui.Rect   // the box the map drew in last
	hover     int       // the prefecture under the pointer, or -1
	lastHover int       // last hovered prefecture kept during tooltip fade-out
	moved     float32   // how far the press being made has dragged
	pressed   bool

	// The prefectures' outlines in DIPs, rebuilt when the camera or the
	// box changes.
	paths []*ui.Path
	key   [7]float32
	// ring and clipBuf are the scratch of clipping the outlines.
	ring, clipBuf []ui.Point

	// Cached marker layout shared by hitMarker and drawMap within a frame.
	markersKey markersCacheKey
	markers    []mapMarker
}

// mapStats are the shows on the map: the Live entries that the search,
// the filters and the map's date scope keep, by prefecture.
type mapStats struct {
	byPref  map[string][]domain.Entry
	unknown []domain.Entry
	total   int
	max     int
}

func (a *App) mapStatsWithGen() (mapStats, uint64) {
	return a.cache.mapStats(a.snap, a.today(), a.mapScope, a.filterKey(), func() mapStats {
		st := mapStats{byPref: map[string][]domain.Entry{}}
		q := a.terms()
		today := a.today()
		for _, e := range a.snap.Entries {
			if e.Kind != domain.EntryLive {
				continue
			}
			switch a.mapScope {
			case MapUpcoming:
				if e.Date.Before(today) {
					continue
				}
			case MapPast:
				if !e.Date.Before(today) {
					continue
				}
			}
			if !a.match(e, q) {
				continue
			}
			st.total++
			prefs := a.entryPrefectures(e)
			if len(prefs) == 0 {
				st.unknown = append(st.unknown, e)
				continue
			}
			for _, p := range prefs {
				st.byPref[p] = append(st.byPref[p], e)
				st.max = max(st.max, len(st.byPref[p]))
			}
		}
		if a.mapScope == MapPast {
			// The latest first, as the past is looked back on.
			for _, evs := range st.byPref {
				reverseEntries(evs)
			}
			reverseEntries(st.unknown)
		}
		return st
	})
}

func (a *App) mapStats() mapStats {
	st, _ := a.mapStatsWithGen()
	return st
}

func reverseEntries(evs []domain.Entry) {
	for i, j := 0, len(evs)-1; i < j; i, j = i+1, j-1 {
		evs[i], evs[j] = evs[j], evs[i]
	}
}

// mapPrefs are the prefectures holding shows, in the order of their codes.
func (st mapStats) prefs() []string {
	var out []string
	for _, p := range geo.Japan().Prefectures {
		if len(st.byPref[p.Name]) > 0 {
			out = append(out, p.Name)
		}
	}
	return out
}

// camera returns the scale (DIPs a map unit) and the origin that put
// the logical camera's center at the box's center.
func (m *mapView) camera(r ui.Rect) (s, ox, oy float32) {
	jp := geo.Japan()
	if !m.centred {
		m.center, m.centred = geo.Point{X: jp.Size.X / 2, Y: jp.Size.Y / 2}, true
	}
	if m.zoom < mapMinZoom {
		m.zoom = mapMinZoom
	}
	return m.cameraAt(r, m.zoom, m.center)
}

func (m *mapView) cameraAt(r ui.Rect, zoom float32, center geo.Point) (s, ox, oy float32) {
	jp := geo.Japan()
	if zoom < mapMinZoom {
		zoom = mapMinZoom
	}
	fit := min(r.W/jp.Size.X, r.H/jp.Size.Y) * 0.94
	s = fit * zoom
	return s, r.X + r.W/2 - center.X*s, r.Y + r.H/2 - center.Y*s
}

func (m *mapView) drawCamera(r ui.Rect) (s, ox, oy float32) {
	if m.visZoom > 0 {
		return m.cameraAt(r, m.visZoom, m.visCenter)
	}
	return m.camera(r)
}

// Direct manipulation takes over at the visible camera rather than jumping
// to the destination of an unfinished zoom spring.
func (m *mapView) stopSmoothZoom() {
	if m.smoothCam && m.visZoom > 0 {
		m.zoom = min(max(m.visZoom, mapMinZoom), mapMaxZoom)
		m.center = m.visCenter
		m.clamp()
	}
	m.smoothCam = false
}

// toMap converts a point of the box's local coordinates to map units.
func (m *mapView) toMap(x, y float32) geo.Point {
	if m.box.W <= 0 || m.box.H <= 0 {
		return m.center
	}
	r := ui.Rect{W: m.box.W, H: m.box.H}
	s, ox, oy := m.camera(r)
	if s <= 0 {
		return m.center
	}
	return geo.Point{X: (x - ox) / s, Y: (y - oy) / s}
}

// zoomAt zooms by f keeping the map point under (x, y), local to the box,
// where it is (snaps immediately for wheel/direct control).
func (m *mapView) zoomAt(f, x, y float32) {
	if m.box.W <= 0 || m.box.H <= 0 {
		m.zoom = min(max(m.zoom*f, mapMinZoom), mapMaxZoom)
		m.clamp()
		m.smoothCam = false
		return
	}
	before := m.toMap(x, y)
	m.zoom = min(max(m.zoom*f, mapMinZoom), mapMaxZoom)
	after := m.toMap(x, y)
	m.center.X += before.X - after.X
	m.center.Y += before.Y - after.Y
	m.clamp()
	m.smoothCam = false
}

// zoomAtSmooth updates the logical camera immediately and marks the visual
// camera to spring smoothly toward it.
func (m *mapView) zoomAtSmooth(f, x, y float32) {
	m.zoomAt(f, x, y)
	m.smoothCam = true
}

// pan moves the map by dx, dy DIPs (snaps immediately for 1:1 drag/trackpad).
func (m *mapView) pan(dx, dy float32) {
	if m.box.W <= 0 || m.box.H <= 0 {
		return
	}
	m.stopSmoothZoom()
	s, _, _ := m.camera(ui.Rect{W: m.box.W, H: m.box.H})
	if s <= 0 {
		return
	}
	m.center.X -= dx / s
	m.center.Y -= dy / s
	m.clamp()
}

// clamp keeps the camera's center over the map.
func (m *mapView) clamp() {
	jp := geo.Japan()
	m.center.X = min(max(m.center.X, 0), jp.Size.X)
	m.center.Y = min(max(m.center.Y, 0), jp.Size.Y)
	if m.zoom <= mapMinZoom {
		m.center = geo.Point{X: jp.Size.X / 2, Y: jp.Size.Y / 2}
	}
}

func (m *mapView) reset() {
	m.zoom, m.centred = mapMinZoom, false
	m.smoothCam = false
}

func (m *mapView) resetSmooth() {
	jp := geo.Japan()
	m.zoom, m.centred = mapMinZoom, true
	m.center = geo.Point{X: jp.Size.X / 2, Y: jp.Size.Y / 2}
	m.smoothCam = true
}

// cachedMarkers reuses marker spring-layout across hitMarker and drawMap
// when neither the filtered stats nor camera/box changed.
func (m *mapView) cachedMarkers(st mapStats, statsGen uint64, r ui.Rect) []mapMarker {
	s, ox, oy := m.drawCamera(r)
	key := markersCacheKey{statsGen: statsGen, cam: [5]float32{s, ox, oy, r.W, r.H}}
	if statsGen != 0 && m.markers != nil && m.markersKey == key {
		return m.markers
	}
	ms := m.layoutMarkersAt(st, s, ox, oy)
	if statsGen != 0 {
		m.markersKey = key
		m.markers = ms
	}
	return ms
}

// hitMarker returns the prefecture whose marker is under (x, y), local
// to the box, where the markers are laid out, the topmost first, or -1.
func (m *mapView) hitMarker(st mapStats, statsGen uint64, x, y float32) int {
	// Draw and hit testing must share an origin, including the page inset.
	ms := m.cachedMarkers(st, statsGen, m.box)
	x, y = x+m.box.X, y+m.box.Y
	for k := len(ms) - 1; k >= 0; k-- { // drawn last, on top
		mk := ms[k]
		rad := mk.r + 2
		if (x-mk.x)*(x-mk.x)+(y-mk.y)*(y-mk.y) <= rad*rad {
			return mk.pref
		}
	}
	return -1
}

// hitPref uses the same visible camera as the markers, even between spring
// frames. The logical camera is already at its destination during a zoom.
func (m *mapView) hitPref(st mapStats, statsGen uint64, x, y float32) int {
	if m.box.W <= 0 || m.box.H <= 0 {
		return -1
	}
	if i := m.hitMarker(st, statsGen, x, y); i >= 0 {
		return i
	}
	s, ox, oy := m.drawCamera(m.box)
	return geo.Japan().Hit(geo.Point{X: (x + m.box.X - ox) / s, Y: (y + m.box.Y - oy) / s})
}

// mapMarker is one prefecture's count marker: its anchor at the capital
// and where it is drawn, in DIPs.
type mapMarker struct {
	pref, n int
	ax, ay  float32 // the capital
	x, y, r float32 // the marker
}

// moved says the marker was pushed so far that it no longer covers its
// capital, which a dot and a leader line then show.
func (mk mapMarker) moved() bool {
	return float32(math.Hypot(float64(mk.x-mk.ax), float64(mk.y-mk.ay))) > mk.r-1
}

// mapMarkerGap is the room left between two markers.
const mapMarkerGap = 3

// layoutMarkers places the markers of the prefectures holding shows so
// that none covers another: Tokyo and Kanagawa, or the six of Kansai, sit
// closer together than their markers are wide. Each starts on its capital
// and overlapping pairs push apart, the busier one moving less, while a
// spring pulls each back home; it settles where the markers just touch.
// Zoomed in, the capitals are far enough apart and nothing moves. The
// result is in drawing order, the busiest last.
func (m *mapView) layoutMarkers(st mapStats, r ui.Rect) []mapMarker {
	s, ox, oy := m.camera(r)
	return m.layoutMarkersAt(st, s, ox, oy)
}

func (m *mapView) layoutMarkersAt(st mapStats, s, ox, oy float32) []mapMarker {
	jp := geo.Japan()
	ms := make([]mapMarker, 0, len(st.byPref))
	for i, pr := range jp.Prefectures {
		n := len(st.byPref[pr.Name])
		if n == 0 {
			continue
		}
		x, y := ox+pr.Capital.X*s, oy+pr.Capital.Y*s
		ms = append(ms, mapMarker{pref: i, n: n, ax: x, ay: y, x: x, y: y, r: markerRadius(n)})
	}
	// Busiest first while laying out, so they claim their capitals.
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].n > ms[j].n })
	const springIters, maxIters = 40, 160
	for it := 0; it < maxIters; it++ {
		overlap := false
		for i := range ms {
			for j := i + 1; j < len(ms); j++ {
				a, b := &ms[i], &ms[j]
				dx, dy := b.x-a.x, b.y-a.y
				need := a.r + b.r + mapMarkerGap
				if dx >= need || dx <= -need || dy >= need || dy <= -need {
					continue
				}
				d := float32(math.Hypot(float64(dx), float64(dy)))
				if d >= need-0.01 {
					continue
				}
				overlap = true
				if d < 0.5 {
					// On top of each other: part along their capitals,
					// or straight down and right when those coincide.
					dx, dy = b.ax-a.ax, b.ay-a.ay
					if d = float32(math.Hypot(float64(dx), float64(dy))); d < 0.5 {
						dx, dy, d = 0.6, 0.8, 1
					}
				}
				ux, uy := dx/d, dy/d
				push := need - d
				// The share each moves goes against its area.
				wa := b.r * b.r / (a.r*a.r + b.r*b.r)
				a.x -= ux * push * wa
				a.y -= uy * push * wa
				b.x += ux * push * (1 - wa)
				b.y += uy * push * (1 - wa)
			}
		}
		if it == 0 && !overlap {
			break // all markers are already at their capitals
		}
		if it < springIters {
			for k := range ms {
				ms[k].x += (ms[k].ax - ms[k].x) * 0.12
				ms[k].y += (ms[k].ay - ms[k].y) * 0.12
			}
			continue
		}
		if !overlap {
			break
		}
	}
	// Draw the quiet ones first, the busiest on top.
	for i, j := 0, len(ms)-1; i < j; i, j = i+1, j-1 {
		ms[i], ms[j] = ms[j], ms[i]
	}
	return ms
}

// updateOutlines reuses the current frame's vector geometry. A paint may
// be replayed, so never reset paths already given to the painter.
func (m *mapView) updateOutlines(r ui.Rect, s, ox, oy float32) {
	prefs := geo.Japan().Prefectures
	key := [7]float32{s, ox, oy, r.X, r.Y, r.W, r.H}
	if m.key == key && len(m.paths) == len(prefs) {
		return
	}
	// Keep masks bounded at deep zoom and clipped strokes outside the card.
	const margin = 24
	view := ui.Rect{X: r.X - margin, Y: r.Y - margin, W: r.W + 2*margin, H: r.H + 2*margin}
	paths := make([]*ui.Path, len(prefs))
	for i, pr := range prefs {
		path := new(ui.Path)
		paths[i] = path
		// Only prefectures straddling the viewport need polygon clipping.
		b := pr.Bounds
		x0, x1 := ox+b.X*s, ox+(b.X+b.W)*s
		y0, y1 := oy+b.Y*s, oy+(b.Y+b.H)*s
		if x1 < view.X || x0 > view.X+view.W || y1 < view.Y || y0 > view.Y+view.H {
			continue
		}
		inside := x0 >= view.X && x1 <= view.X+view.W && y0 >= view.Y && y1 <= view.Y+view.H
		for _, ring := range pr.Rings {
			if inside && len(ring) >= 3 {
				path.MoveTo(ox+ring[0].X*s, oy+ring[0].Y*s)
				for _, pt := range ring[1:] {
					path.LineTo(ox+pt.X*s, oy+pt.Y*s)
				}
				path.Close()
				continue
			}
			m.ring = m.ring[:0]
			for _, pt := range ring {
				m.ring = append(m.ring, ui.Point{X: ox + pt.X*s, Y: oy + pt.Y*s})
			}
			pts := clipRing(m.ring, view, &m.clipBuf)
			if len(pts) >= 3 {
				path.MoveTo(pts[0].X, pts[0].Y)
				for _, pt := range pts[1:] {
					path.LineTo(pt.X, pt.Y)
				}
				path.Close()
			}
		}
	}
	m.key, m.paths = key, paths
}

// clipRing clips a closed ring to the rectangle v (Sutherland–Hodgman),
// one edge of v at a time; buf holds the scratch. A ring wholly inside v
// comes back as it is, one wholly outside as nothing.
func clipRing(pts []ui.Point, v ui.Rect, buf *[]ui.Point) []ui.Point {
	if len(pts) == 0 {
		return nil
	}
	minX, minY, maxX, maxY := pts[0].X, pts[0].Y, pts[0].X, pts[0].Y
	for _, p := range pts[1:] {
		minX, maxX = min(minX, p.X), max(maxX, p.X)
		minY, maxY = min(minY, p.Y), max(maxY, p.Y)
	}
	x0, y0, x1, y1 := v.X, v.Y, v.X+v.W, v.Y+v.H
	switch {
	case maxX < x0 || minX > x1 || maxY < y0 || minY > y1:
		return nil
	case minX >= x0 && maxX <= x1 && minY >= y0 && maxY <= y1:
		return pts
	}
	in := append((*buf)[:0], pts...)
	var out []ui.Point
	for edge := range 4 {
		inside := func(p ui.Point) bool {
			switch edge {
			case 0:
				return p.X >= x0
			case 1:
				return p.X <= x1
			case 2:
				return p.Y >= y0
			}
			return p.Y <= y1
		}
		cross := func(a, b ui.Point) ui.Point {
			var t float32
			switch edge {
			case 0:
				t = (x0 - a.X) / (b.X - a.X)
			case 1:
				t = (x1 - a.X) / (b.X - a.X)
			case 2:
				t = (y0 - a.Y) / (b.Y - a.Y)
			default:
				t = (y1 - a.Y) / (b.Y - a.Y)
			}
			return ui.Point{X: a.X + (b.X-a.X)*t, Y: a.Y + (b.Y-a.Y)*t}
		}
		out = out[:0]
		for k, cur := range in {
			prev := in[(k+len(in)-1)%len(in)]
			switch ci, pi := inside(cur), inside(prev); {
			case ci && pi:
				out = append(out, cur)
			case ci:
				out = append(out, cross(prev, cur), cur)
			case pi:
				out = append(out, cross(prev, cur))
			}
		}
		if len(out) == 0 {
			return nil
		}
		in, out = out, in
	}
	*buf = in
	return in
}
