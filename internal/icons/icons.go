// Package icons provides dynamic Kubai icons (via kubai-icons/packages/mygo)
// and dynamic currentColor vector Jelly icons exported from madeofjelly 0.3.0.
package icons

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/kubai"
	"github.com/kubai087/kubai-icons/packages/mygo/line"
)

//go:embed jelly/*.svg jelly.json.gz
var assets embed.FS

type kubaiSpec struct {
	illustration func() *kubai.Icon
	icon         func() *line.Icon
	variant      line.Variant
	strokeWidth  float64 // 0 uses kubaiStrokeWidth
}

// kubaiStrokeWidth matches the stroke weight used throughout LiveDoki.
const kubaiStrokeWidth = 1.9

var defaultInk = ui.Hex("#2E2A28")

var kubaiSpecs = map[Name]kubaiSpec{
	Arrow:        {icon: line.ArrowRight, variant: line.Outline},
	Broom:        {icon: line.BroomSparkles, variant: line.Outline},
	CacheBroom:   {illustration: kubai.Broom},
	Info:         {icon: line.BadgeInfo, variant: line.Fill},
	InfoActive:   {icon: line.BadgeInfo, variant: line.Fill},
	Document:     {icon: line.FileText, variant: line.Outline},
	ExpandLog:    {icon: line.History, variant: line.Outline},
	Venue:        {icon: line.MapPinned, variant: line.Fill},
	Tour:         {icon: line.MusicPlayer, variant: line.Fill},
	Notes:        {icon: line.BadgeInfo, variant: line.Fill},
	GeneralSale:  {icon: line.Ticket, variant: line.Fill},
	RSS:          {icon: line.Radio, variant: line.Fill},
	Announcement: {icon: line.Megaphone, variant: line.Fill},
	NextShow:     {icon: line.Megaphone, variant: line.Outline, strokeWidth: 1.75},
	Sync:         {icon: line.CloudSync, variant: line.Fill},

	ToolSynced:         {icon: line.CloudCheck, variant: line.Fill},
	ToolSyncFailed:     {icon: line.CloudX, variant: line.Fill},
	FooterSuspended:    {icon: line.CircleMinus, variant: line.Fill},
	Suspended:          {icon: line.Ban, variant: line.Fill},
	Empty:              {icon: line.FileX, variant: line.Fill},
	PurchaseTicket:     {icon: line.Ticket, variant: line.Outline},
	StageSync:          {icon: line.Sync, variant: line.Outline},
	StageOpen:          {icon: line.SquareArrowUpRight, variant: line.Outline},
	StageDelete:        {icon: line.Trash, variant: line.Outline},
	StageRSS:           {icon: line.RSS, variant: line.Outline},
	StageDemo:          {icon: line.Flask, variant: line.Outline},
	SettingsGeneral:    {icon: line.Sliders, variant: line.Outline},
	SettingsAppearance: {icon: line.SwatchBook, variant: line.Outline},
	SettingsArtists:    {icon: line.Disc, variant: line.Outline},
	SettingsData:       {icon: line.RadioTower, variant: line.Outline},
	SettingsShortcuts:  {icon: line.Command, variant: line.Outline},
	SettingsCredits:    {icon: line.Flower, variant: line.Outline},
}

type clip struct {
	MS     float64
	Frames []string
	rest   *ui.SVG
	active func() []*ui.SVG
}

var jellyClips = map[Name]*clip{}

func init() {
	file, err := assets.Open("jelly.json.gz")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	archive, err := gzip.NewReader(file)
	if err != nil {
		panic(err)
	}
	defer archive.Close()
	if err = json.NewDecoder(archive).Decode(&jellyClips); err != nil {
		panic(err)
	}
	for name, motion := range jellyClips {
		motion.rest = ui.MustParseSVG(read("jelly/" + string(name) + ".svg"))
		// Parse animated SVGs lazily the first time a role is actually played.
		motion.active = sync.OnceValue(func() []*ui.SVG {
			frames := make([]*ui.SVG, len(motion.Frames))
			for i, src := range motion.Frames {
				frames[i] = ui.MustParseSVG([]byte(src))
			}
			return frames
		})
	}
}

func read(file string) []byte {
	data, err := assets.ReadFile(file)
	if err != nil {
		panic(err)
	}
	return data
}

// Each instance plays once per pointer entry, keyboard focus, or selection
// change. Shared artwork carries no playback state and idle controls schedule
// no frames.
type playback struct {
	hot      bool
	selected bool
	start    time.Time
}

func frame(c *ui.Context, e ui.Element, role Name, selected, extraHot bool, period time.Duration, n int) int {
	if c.Preferences().ReduceMotion || n == 0 || period <= 0 {
		return -1
	}
	hot := extraHot || e.Hovered() || e.FocusVisible()
	state := ui.Local(e, role, func() playback { return playback{selected: selected} })
	if !hot && !selected {
		state.start = time.Time{}
	} else if hot && !state.hot || selected && !state.selected {
		state.start = c.Now()
	}
	state.hot, state.selected = hot, selected
	if state.start.IsZero() {
		return -1
	}
	elapsed := c.Now().Sub(state.start)
	if elapsed < 0 || elapsed >= period {
		return -1
	}
	c.After(period / time.Duration(n))
	return int(elapsed * time.Duration(n) / period)
}

func jellySVG(c *ui.Context, e ui.Element, name Name, selected, extraHot bool) *ui.SVG {
	motion := jellyClips[name]
	if motion == nil {
		return nil
	}
	svg := motion.rest
	if i := frame(c, e, name, selected, extraHot, time.Duration(motion.MS*float64(time.Millisecond)), len(motion.Frames)); i >= 0 {
		svg = motion.active()[i]
	}
	return svg
}

// Draw renders an icon role at size×size DIPs in col, playing its motion on
// hover or keyboard focus (unless ReduceMotion is enabled).
func Draw(c *ui.Context, name Name, size float32, col ui.Color) ui.Element {
	return DrawHot(c, name, size, col, false)
}

// DrawHot renders an icon role at size×size DIPs in col, playing its motion
// when either the icon itself or its owning control (hot) is hovered/focused.
func DrawHot(c *ui.Context, name Name, size float32, col ui.Color, hot bool) ui.Element {
	if spec, ok := kubaiSpecs[name]; ok {
		ink := col
		if ink == (ui.Color{}) {
			ink = defaultInk
		}
		var el ui.Element
		if spec.illustration != nil {
			el = spec.illustration().View(c, kubai.Options{Size: size, Color: ink, Hovered: hot, NoShadow: true})
		} else {
			sw := spec.strokeWidth
			if sw == 0 {
				sw = kubaiStrokeWidth
			}
			el = spec.icon().View(c, line.Options{
				Size:        size,
				Color:       ink,
				Variant:     spec.variant,
				StrokeWidth: sw,
				Hovered:     hot,
			})
		}
		if ink.A > 0 && ink.A < 255 {
			el.Opacity(float32(ink.A) / 255)
		}
		return el
	}
	slot := ui.Box(c).Size(size, size).Center()
	svg := jellySVG(c, slot, name, false, hot)
	return slot.Children(func() {
		im := ui.Image(c, svg).Size(size, size)
		if col != (ui.Color{}) {
			im.TextColor(col)
		}
	})
}

// SyncView renders a sync state icon. When name is Sync and running is true,
// it periodically triggers CloudSync's built-in inner-arrow rotation instead
// of spinning the entire cloud silhouette.
func SyncView(c *ui.Context, name Name, size float32, col ui.Color, hot, running bool) ui.Element {
	if (name == Sync || name == StageSync) && running && !c.Preferences().ReduceMotion {
		const periodMs = 900
		const activeMs = 850
		nowMs := c.Now().UnixMilli()
		phase := nowMs % periodMs
		if phase < 0 {
			phase += periodMs
		}
		pulse := phase < activeMs
		var nextMs int64
		if pulse {
			nextMs = activeMs - phase
		} else {
			nextMs = periodMs - phase
		}
		el := DrawHot(c, name, size, col, true && pulse)
		c.After(time.Duration(nextMs) * time.Millisecond)
		return el
	}
	return DrawHot(c, name, size, col, hot)
}

// DrawNav renders a navigation icon driven by item's hover, keyboard focus,
// or selection transition. Kubai roles play a brief one-shot pulse when
// selected changes from false to true so every icon animates without looping
// at rest.
func DrawNav(c *ui.Context, item ui.Element, name Name, size float32, col ui.Color, selected bool) ui.Element {
	hot := item.Hovered() || item.FocusVisible()
	if _, ok := kubaiSpecs[name]; ok {
		pulse := false
		if !c.Preferences().ReduceMotion {
			const pulseDuration = 450 * time.Millisecond
			state := ui.Local(item, name, func() playback { return playback{selected: selected} })
			if selected && !state.selected {
				state.start = c.Now()
			}
			state.selected = selected
			if !state.start.IsZero() {
				elapsed := c.Now().Sub(state.start)
				if elapsed >= 0 && elapsed < pulseDuration {
					pulse = true
					c.After(pulseDuration - elapsed)
				} else {
					state.start = time.Time{}
				}
			}
		}
		return DrawHot(c, name, size, col, hot || pulse)
	}
	slot := ui.Box(c).Size(size, size).Center()
	svg := jellySVG(c, item, name, selected, hot)
	return slot.Children(func() {
		im := ui.Image(c, svg).Size(size, size)
		if col != (ui.Color{}) {
			im.TextColor(col)
		}
	})
}

// NavSVG returns the current resting or active Jelly SVG for a navigation item,
// driven by item's hover, keyboard focus, or selection change.
func NavSVG(c *ui.Context, item ui.Element, id string, selected bool) *ui.SVG {
	name := NavName(id)
	if name == "" {
		return nil
	}
	return jellySVG(c, item, name, selected, false)
}

// NavView renders a sidebar/topbar navigation Jelly icon in col, animated by
// item's hover, focus, or selection transition.
func NavView(c *ui.Context, item ui.Element, id string, size float32, col ui.Color, selected bool) ui.Element {
	svg := NavSVG(c, item, id, selected)
	im := ui.Image(c, svg).Size(size, size)
	if col != (ui.Color{}) {
		im.TextColor(col)
	}
	return im
}

// Image renders an icon without an explicit color. Callers should prefer Draw
// so Kubai icons receive an exact color matching the surrounding surface.
func Image(c *ui.Context, name Name, size float32) ui.Element {
	return DrawHot(c, name, size, ui.Color{}, false)
}

// ImageHot renders an icon without an explicit color, driven by hot. Callers
// should prefer DrawHot so Kubai icons receive an exact color.
func ImageHot(c *ui.Context, name Name, size float32, hot bool) ui.Element {
	return DrawHot(c, name, size, ui.Color{}, hot)
}
