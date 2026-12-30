// Package theme is the Spotlight design system of LiveDoki: the color
// tokens of the color spec, the MyGo theme built from them, and the layout
// metrics of the macOS window.
package theme

import (
	"math"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
)

// Brand colors (Spotlight color spec).
var (
	PaperIvory    = ui.Hex("#F4EFE6") // 主背景（暖纸底）
	InkCharcoal   = ui.Hex("#2E2A28") // 主文字、线条、默认图标
	LiveCoral     = ui.Hex("#E85A3A") // 选中、Live 标记、关键操作（控制在 3–5%）
	WarmSpotlight = ui.Hex("#FFD9A8") // 柔和高亮
	MistGray      = ui.Hex("#D8D1C7") // 分隔线、网格
	SoftAsh       = ui.Hex("#C7C0B6") // 次要、未激活
	CloudWhite    = ui.Hex("#FFFEFB") // 主板、浮白卡
)

// Solid button fills are deepened for legibility. Icons, markers and
// highlights retain the original Spotlight pigments.
var (
	SurfaceMuted       = ui.Hex("#EFEAE1") // 四阶弱区
	AccentTint         = WarmSpotlight
	Action             = ui.Hex("#BB4025")
	CoralText          = LiveCoral.Mix(InkCharcoal, 0.36)
	Destructive        = ui.Hex("#C82828") // 独立冷正红危险色（与暖珊瑚区分）
	DestructiveHover   = ui.Hex("#B21E1E")
	DestructivePressed = ui.Hex("#991818")
	DestructiveTint    = Destructive.Alpha(0.11)
	DestructiveText    = ui.Hex("#B01E1E")
	TextSecondary      = InkCharcoal.Mix(SoftAsh, 0.40)
	TextDisabled       = InkCharcoal.Mix(SoftAsh, 0.65)
	Hover              = WarmSpotlight.Alpha(0.26).Over(CloudWhite)
	Pressed            = WarmSpotlight.Alpha(0.45).Over(CloudWhite)
	SelectedBg         = WarmSpotlight.Alpha(0.55).Over(CloudWhite)
	OutsideMonth       = CloudWhite        // matches Apple Calendar: adjacent months stay on column fill, differentiated by muted numerals
	WeekendCell        = ui.Hex("#F6F5F3") // subtle neutral wash for Sat/Sun columns, matching Apple Calendar light mode
	StatusSuccess      = ui.Hex("#22B05E")
	StatusInfo         = ui.Hex("#3D86F5")
	StatusWarning      = ui.Hex("#FF9A1F")
	StatusError        = ui.Hex("#EF4444")
	DisabledOpacity    = float32(0.45)
)

// 5-tier mathematical nesting radii.
const (
	RadiusXS   = 4   // 标签、翻页牌、键帽
	RadiusSM   = 8   // 输入框、列表行、演出卡
	RadiusMD   = 12  // 卡片、分区容器
	RadiusLG   = 16  // 主板、侧栏、并排详情
	RadiusXL   = 20  // 临时浮层、对话框
	RadiusFull = 999 // 胶囊按钮、徽标、滑块、图标圆
)

// 4-step icon scale inside pages.
const (
	IconXS = 12
	IconSM = 14
	IconMD = 16
	IconLG = 18
)

// Layout metrics in DIPs.
const (
	WindowWidth    = 1280
	WindowHeight   = 820
	MinWidth       = 1100
	MinHeight      = 680
	TitleBarHeight = 52 // the toolbar shares the band with the traffic lights
	TrafficLightX  = 20 // the close button's corner: centered in the band
	TrafficLightY  = 19 // (52 - 14) / 2, 14 being the buttons' height

	SidebarWidth   = 192
	InspectorWidth = 320
	ContentPadding = 20
	Radius         = RadiusSM
	CardRadius     = RadiusMD
	IconSize       = IconLG
	ToolButton     = 30
	HourHeight     = 44 // week / day views
	TimeGutter     = 76
)

// WeekStart is the first column of the month and week views: Monday, or
// Sunday when the user chose it on the settings page.
var WeekStart = time.Monday

// DisplayZone is the zone every time is shown in.
var DisplayZone = domain.Tokyo

// Spotlight returns the MyGo theme of the app.
func Spotlight() *ui.Theme {
	t := *ui.LightTheme()
	t.Dark = false
	t.Background = SurfaceMuted
	t.Surface = CloudWhite
	// MyGo's own hover, as the sidebar's items: the same light wash of ink
	// the glass controls use, so a row of the sidebar does not darken more
	// than the glass around it. The opaque cards keep theme.Hover.
	t.SurfaceHover = GlassHover
	t.SurfacePressed = Pressed
	t.Border = MistGray
	t.Text = InkCharcoal
	t.TextMuted = TextSecondary
	t.Accent = Action
	t.AccentHover = Action.Mix(InkCharcoal, 0.08)
	t.AccentPressed = Action.Mix(InkCharcoal, 0.16)
	t.AccentText = CloudWhite
	t.Danger = Destructive
	t.Warning = StatusWarning
	t.Success = StatusSuccess
	t.Selection = AccentTint
	t.Focus = LiveCoral.Alpha(0.6)
	t.Inverse = InkCharcoal
	t.InverseText = CloudWhite
	t.Scrollbar = SoftAsh
	// MyGo's 6 DIP bars read heavy against the app's 1 DIP rules.
	t.ScrollbarWidth = 4
	t.Radius = Radius
	// The sidebar's item metrics and the icon the app repaints over a
	// focused item assume MyGo's 4 DIP spacing unit.
	t.Spacing = 4
	t.Font = FontUI
	t.FontSize = FontBody
	return &t
}

// KindColor is the marker color of a calendar entry. Postponed and
// cancelled shows use the error color whatever their kind.
func KindColor(k domain.EntryKind, st domain.Status) ui.Color {
	switch st {
	case domain.StatusPostponed, domain.StatusCancelled:
		return StatusError
	}
	switch k {
	case domain.EntryLive:
		return LiveCoral
	case domain.EntryLotteryOpen, domain.EntryLotteryClose:
		return StatusWarning
	case domain.EntryResult:
		return StatusInfo
	case domain.EntrySaleOpen:
		return StatusSuccess
	default:
		return SoftAsh
	}
}

// Legend lists the markers the calendar explains, in order; the views
// name them in the language the app shows.
var Legend = []ui.Color{LiveCoral, StatusWarning, StatusInfo, StatusSuccess, StatusError}

// Liquid Glass layout: window-chrome panes (rail/sidebar and toolbar
// capsules) use native macOS NSGlassEffectView on macOS 26+ and fall back to
// solid surfaces elsewhere; floating in-sheet overlays use Regular glass
// (or solid surfaces under Reduce Transparency).
const (
	PaneInset         = 8  // gap between a pane and the window's edge
	PaneGap           = 8  // gap between the panes and the sheet
	NavInset          = 10 // expanded sidebar horizontal padding
	PaneRadius        = RadiusLG
	SheetRadius       = RadiusLG
	FloatingRadius    = RadiusXL
	SectionCardRadius = RadiusMD
	CapsuleH          = 36 // toolbar capsules; 3 + ControlH(30) + 3, pill radius = 18
	ControlH          = 30
	SettingLabelW     = 120
	ToggleButton      = 28

	NavRowH     = 40
	NavIcon     = 20 // an item's icon in the expanded sidebar (Jelly 20pt)
	NavTextLeft = 41 // where an item's label starts: 10 + 20 + 11
	NavFontSize = 14
)

// Warm paper four-tier surfaces, dual neutral borders, neutral charcoal
// shadows, and glass sheen interaction states.
var (
	WindowBackdrop = ui.Hex("#F4EFE6")
	CardSurface    = ui.Hex("#FBF9F6")
	Hairline       = ui.RGBA(46, 42, 40, 0.08)
	PaperRim       = ui.RGBA(46, 42, 40, 0.045)
	ControlBorder  = ui.RGBA(46, 42, 40, 0.16)

	ShadowSubtle = ui.RGBA(46, 42, 40, 0.055)
	ShadowPop    = ui.RGBA(46, 42, 40, 0.10)
	ShadowFloat  = ui.RGBA(46, 42, 40, 0.16)

	SidebarGlassFill      = ui.RGBA(255, 255, 255, 0.44)
	CapsuleGlassFill      = ui.RGBA(255, 255, 255, 0.36)
	GlassInnerRim         = ui.RGBA(255, 255, 255, 0.68)
	GlassShadowTight      = ShadowSubtle
	GlassShadowSoft       = ui.RGBA(46, 42, 40, 0.028)
	SidebarSelectedGlass  = ui.RGBA(255, 255, 255, 0.76)
	SidebarSelectedRim    = ui.RGBA(255, 255, 255, 0.84)
	SidebarSelectedShadow = ui.RGBA(46, 42, 40, 0.07)
	GlassSheenHover       = ui.RGBA(255, 255, 255, 0.46)
	GlassSheenRim         = ui.RGBA(255, 255, 255, 0.78)
	GlassSheenPressed     = ui.RGBA(46, 42, 40, 0.09)

	FlapLit         = InkCharcoal.Mix(SoftAsh, 0.12)
	FlapShade       = InkCharcoal.Mix(ui.Hex("#000000"), 0.30)
	FlapDigit       = CloudWhite
	FlapSeam        = ui.Hex("#000000").Alpha(0.55)
	PanelShadow     = ShadowPop
	SheetShadow     = ui.RGBA(46, 42, 40, 0.045)
	FloatingShadow  = ShadowFloat
	TodayTint       = LiveCoral.Alpha(0.05).Over(CloudWhite)
	GlassHover      = ui.RGBA(46, 42, 40, 0.055)
	GlassPressed    = ui.RGBA(46, 42, 40, 0.11)
	GlassSelected   = ui.RGBA(239, 103, 55, 0.12)
	GlassLine       = Hairline
	GridLine        = Hairline
	CardLine        = PaperRim
	GlassTrackFill  = ui.RGBA(46, 42, 40, 0.065)
	GlassFieldFill  = ui.RGBA(255, 255, 255, 0.62)
	FloatingEdge    = Hairline
	NavSelectedText = CoralText
	EndedVeil       = CloudWhite.Alpha(0.24)
)

// FloatingControlMaterial is the Regular glass shell of floating in-sheet
// controls such as the map zoom pill, map legend, settings rail, popovers,
// menus, and toasts.
func FloatingControlMaterial() glass.Glass {
	return glass.Glass{Style: glass.Regular}
}

// FloatingPanelMaterial is the Regular Liquid Glass shell of floating
// overlay panels (Detail B, Filter B, dialogs, modals, and non-native chrome).
func FloatingPanelMaterial() glass.Glass {
	return glass.Glass{Style: glass.Regular, Clarity: 0.25}
}

// FloatingInteractiveMaterial is the interactive Regular Liquid Glass shell
// for pressable floating controls (grows slightly on press, brightens rim on hover).
func FloatingInteractiveMaterial() glass.Glass {
	return glass.Glass{Style: glass.Regular, Interactive: true}
}

// ArtistPalette is how an artist's theme color shows on the calendar.
type ArtistPalette struct {
	Base   ui.Color // the color itself (avatar ring, legend)
	Accent ui.Color // the chip's bar: the color, darkened if too light to see
	Tint   ui.Color // the chip's background
	Hover  ui.Color // the chip's background under the pointer
	Strong ui.Color // the chip's background when selected
	Text   ui.Color // the artist's name on Tint, at least 4.5:1
	OnBase ui.Color // text on Base (initials of an avatar without picture)
}

// Artist returns the palette of a theme color.
func Artist(col ui.Color) ArtistPalette {
	col.A = 255
	p := ArtistPalette{Base: col}
	p.Accent = col
	for i := 0; i < 8 && Luminance(p.Accent) > 0.45; i++ {
		p.Accent = p.Accent.Mix(InkCharcoal, 0.15)
	}
	p.Tint = col.Alpha(0.16).Over(CloudWhite)
	p.Hover = col.Alpha(0.26).Over(CloudWhite)
	p.Strong = col.Alpha(0.38).Over(CloudWhite)
	p.Text = p.Accent
	for i := 0; i < 10 && Contrast(p.Text, p.Strong) < 4.5; i++ {
		p.Text = p.Text.Mix(InkCharcoal, 0.2)
	}
	p.OnBase = CloudWhite
	if Contrast(CloudWhite, col) < 3 {
		p.OnBase = InkCharcoal
	}
	return p
}

// Luminance is a color's relative luminance (WCAG 2).
func Luminance(c ui.Color) float64 {
	lin := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// Contrast is the WCAG contrast ratio of two colors.
func Contrast(a, b ui.Color) float64 {
	la, lb := Luminance(a), Luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Past markers use a neutral palette, independent of artist or ticket type.
var pastMarker = ArtistPalette{
	Base: ui.Hex("#949494"), Accent: ui.Hex("#A4A4A4"),
	Tint: ui.Hex("#F4F4F4"), Hover: ui.Hex("#E7E7E7"), Strong: ui.Hex("#DADADA"),
	Text: ui.Hex("#5C5C5C"), OnBase: InkCharcoal,
}

// CalendarPalette keeps the artist pigment in the narrow marker. Derive
// the fill and type from that same pigment, including monochrome artwork.
// Light pigments need more ink on ivory than near-black photographs do.
func CalendarPalette(base ui.Color, date, today domain.Date) ArtistPalette {
	if date.Before(today) {
		return pastMarker
	}
	p := Artist(base)
	ink := p.Accent.Mix(InkCharcoal, 0.16)
	strength := float32(0.09)
	if date == today {
		strength = 0.16
	} else {
		p.Accent = p.Accent.Mix(CloudWhite, 0.18)
	}
	return eventTints(p, ink, strength, 0.25)
}

// TodayLive boosts chroma around the same lightness midpoint. Ticket
// milestones and cancelled or postponed shows keep their status palette.
func TodayLive(base ui.Color) ArtistPalette {
	p := Artist(base)
	c := p.Accent
	mid := (float32(max(c.R, c.G, c.B)) + float32(min(c.R, c.G, c.B))) / 2
	channel := func(v uint8) uint8 {
		return uint8(min(float32(255), max(float32(0), mid+(float32(v)-mid)*1.20)) + .5)
	}
	p.Accent = ui.RGB(channel(c.R), channel(c.G), channel(c.B))
	return eventTints(p, p.Accent.Mix(InkCharcoal, 0.07), 0.19, 0.28)
}

func eventTints(p ArtistPalette, ink ui.Color, strength, textMix float32) ArtistPalette {
	strength *= 0.78 + 0.8*float32(Luminance(ink))
	p.Tint = CloudWhite.Mix(ink, strength)
	p.Hover = CloudWhite.Mix(ink, strength+0.04)
	p.Strong = CloudWhite.Mix(ink, strength+0.09)
	p.Text = ink.Mix(InkCharcoal, textMix)
	for i := 0; i < 12 && Contrast(p.Text, p.Strong) < 4.5; i++ {
		p.Text = p.Text.Mix(InkCharcoal, 0.2)
	}
	return p
}

// Detail softens venue and time text without losing legibility on selection.
func (p ArtistPalette) Detail() ui.Color {
	if p == pastMarker {
		return p.Text
	}
	col := p.Text.Mix(TextSecondary, 0.62)
	for i := 0; i < 8 && Contrast(col, p.Strong) < 4.5; i++ {
		col = col.Mix(InkCharcoal, 0.1)
	}
	return col
}

// LiveFill carries a little more pigment near the artist stripe, fading
// toward the paper. Both stops stay within the tested text contrast range.
func (p ArtistPalette) LiveFill(fill ui.Color) (ui.Color, ui.Color) {
	return fill.Mix(p.Strong, 0.62), fill.Mix(CloudWhite, 0.23)
}

// Matte-Obsidian Stage palette used inside the Sources page content sheet.
var (
	StageBg         = ui.Hex("#0B0B0C")
	StagePanel      = ui.Hex("#141416")
	StagePanelSoft  = ui.Hex("#1B1B1E")
	StagePanelHover = ui.Hex("#202024")
	StageInk        = ui.Hex("#F2F0EB")
	StageMuted      = ui.Hex("#9C9891")
	StageSubtle     = ui.Hex("#6F6C67")
	StageLine       = ui.Hex("#262523")
	StageLineStrong = ui.Hex("#363431")
	StageError      = ui.Hex("#F87171")
	StageWarn       = ui.Hex("#F59E0B")
)

// StageAccent returns an artist's pigment brightened enough to read clearly
// against StageBg (WCAG contrast >= 4.5:1), including monochrome/dark photos.
func StageAccent(col ui.Color) ui.Color {
	col.A = 255
	out := col
	for i := 0; i < 12 && Contrast(out, StageBg) < 4.5; i++ {
		out = out.Mix(StageInk, 0.16)
	}
	return out
}
