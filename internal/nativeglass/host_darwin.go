//go:build darwin

package nativeglass

import (
	"math"
	"runtime"
	"slices"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type nsPoint struct{ X, Y float64 }
type nsSize struct{ Width, Height float64 }
type nsRect struct {
	Origin nsPoint
	Size   nsSize
}

func rectChanged(a, b nsRect) bool {
	const eps = 0.25
	return math.Abs(a.Origin.X-b.Origin.X) > eps ||
		math.Abs(a.Origin.Y-b.Origin.Y) > eps ||
		math.Abs(a.Size.Width-b.Size.Width) > eps ||
		math.Abs(a.Size.Height-b.Size.Height) > eps
}

var (
	loadOnce       sync.Once
	msgInitRect    func(objc.ID, objc.SEL, nsRect) objc.ID
	msgSetRect     func(objc.ID, objc.SEL, nsRect)
	msgConvertRect func(objc.ID, objc.SEL, nsRect, objc.ID) nsRect
	msgSetFloat    func(objc.ID, objc.SEL, float64)
	msgSetBool     func(objc.ID, objc.SEL, bool)
	msgColor       func(objc.ID, objc.SEL, float64, float64, float64, float64) objc.ID

	selAlloc                        = objc.RegisterName("alloc")
	selRelease                      = objc.RegisterName("release")
	selContentView                  = objc.RegisterName("contentView")
	selSubviews                     = objc.RegisterName("subviews")
	selCount                        = objc.RegisterName("count")
	selObjectAtIndex                = objc.RegisterName("objectAtIndex:")
	selFirstObject                  = objc.RegisterName("firstObject")
	selIsKindOfClass                = objc.RegisterName("isKindOfClass:")
	selInitWithFrame                = objc.RegisterName("initWithFrame:")
	selSetFrame                     = objc.RegisterName("setFrame:")
	selConvertRectFromView          = objc.RegisterName("convertRect:fromView:")
	selSetCornerRadius              = objc.RegisterName("setCornerRadius:")
	selSetStyle                     = objc.RegisterName("setStyle:")
	selSetTintColor                 = objc.RegisterName("setTintColor:")
	selColorWithSRGB                = objc.RegisterName("colorWithSRGBRed:green:blue:alpha:")
	selSetHidden                    = objc.RegisterName("setHidden:")
	selAddSubviewPositionedRelative = objc.RegisterName("addSubview:positioned:relativeTo:")
	selRemoveFromSuperview          = objc.RegisterName("removeFromSuperview")
	selStringWithUTF8               = objc.RegisterName("stringWithUTF8String:")
	selAppearanceNamed              = objc.RegisterName("appearanceNamed:")
	selSetAppearance                = objc.RegisterName("setAppearance:")
	selBegin                        = objc.RegisterName("begin")
	selSetDisableActions            = objc.RegisterName("setDisableActions:")
	selCommit                       = objc.RegisterName("commit")
)

func loadObjC() {
	loadOnce.Do(func() {
		libObjC, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_GLOBAL|purego.RTLD_NOW)
		if err != nil {
			panic("nativeglass: cannot load libobjc: " + err.Error())
		}
		msgSendAddr, err := purego.Dlsym(libObjC, "objc_msgSend")
		if err != nil {
			panic("nativeglass: missing objc_msgSend: " + err.Error())
		}
		stretAddr := msgSendAddr
		if runtime.GOARCH == "amd64" {
			stretAddr, err = purego.Dlsym(libObjC, "objc_msgSend_stret")
			if err != nil {
				panic("nativeglass: missing objc_msgSend_stret: " + err.Error())
			}
		}
		purego.RegisterFunc(&msgInitRect, msgSendAddr)
		purego.RegisterFunc(&msgSetRect, msgSendAddr)
		purego.RegisterFunc(&msgConvertRect, stretAddr)
		purego.RegisterFunc(&msgSetFloat, msgSendAddr)
		purego.RegisterFunc(&msgSetBool, msgSendAddr)
		purego.RegisterFunc(&msgColor, msgSendAddr)
	})
}

func applyTint(v objc.ID, c ui.Color) {
	if c.A == 0 {
		v.Send(selSetTintColor, uintptr(0))
		return
	}
	col := msgColor(objcClass("NSColor"), selColorWithSRGB,
		float64(c.R)/255, float64(c.G)/255, float64(c.B)/255, float64(c.A)/255)
	v.Send(selSetTintColor, uintptr(col))
}

func objcClass(name string) objc.ID {
	return objc.ID(objc.GetClass(name))
}

func nsString(s string) objc.ID {
	b := append([]byte(s), 0)
	return objcClass("NSString").Send(selStringWithUTF8, unsafe.Pointer(&b[0]))
}

func withoutAnimation(fn func()) {
	tx := objcClass("CATransaction")
	if tx != 0 {
		tx.Send(selBegin)
		msgSetBool(tx, selSetDisableActions, true)
		defer tx.Send(selCommit)
	}
	fn()
}

type glassEntry struct {
	view   objc.ID
	frame  nsRect
	radius float64
	tint   ui.Color
	hidden bool
}

// Host owns NSGlassEffectView instances inserted beneath a MyGo window's
// surface view. All methods must be called on the main thread.
type Host struct {
	available    bool
	visible      bool
	closed       bool
	root         objc.ID
	surface      objc.ID
	views        map[string]glassEntry
	lastVisible  bool
	lastSurfaces []Surface
}

// Supported reports whether macOS provides AppKit NSGlassEffectView.
func Supported() bool {
	return objc.GetClass("NSGlassEffectView") != 0
}

// PinLightAppearance pins win to Aqua so macOS Dark Mode never draws dark
// glass beneath LiveDoki's light palette.
func PinLightAppearance(win *mygo.Window) {
	if win == nil || win.NativeHandle() == 0 {
		return
	}
	nsWin := objc.ID(win.NativeHandle())
	if aqua := objcClass("NSAppearance").Send(selAppearanceNamed, nsString("NSAppearanceNameAqua")); aqua != 0 {
		nsWin.Send(selSetAppearance, aqua)
	}
}

// Attach connects native NSGlassEffectView panes to win on macOS 26+.
// On older systems or unexpected hierarchies it returns an unavailable Host.
func Attach(win *mygo.Window) *Host {
	h := &Host{}
	if win == nil || win.NativeHandle() == 0 {
		return h
	}
	if !Supported() {
		return h
	}
	loadObjC()

	nsWin := objc.ID(win.NativeHandle())
	PinLightAppearance(win)

	root := nsWin.Send(selContentView)
	if root == 0 {
		return h
	}
	subviews := root.Send(selSubviews)
	if subviews == 0 {
		return h
	}
	count := int(subviews.Send(selCount))
	var surface objc.ID
	surfaceCls := objcClass("MyGoSurfaceView")
	if surfaceCls != 0 {
		for i := 0; i < count; i++ {
			v := subviews.Send(selObjectAtIndex, uintptr(i))
			if v != 0 && objc.Send[bool](v, selIsKindOfClass, surfaceCls) {
				surface = v
				break
			}
		}
	}
	if surface == 0 && count == 1 {
		surface = subviews.Send(selFirstObject)
	}
	if surface == 0 {
		return h
	}

	return &Host{
		available: true,
		visible:   true,
		root:      root,
		surface:   surface,
		views:     map[string]glassEntry{},
	}
}

// Available reports whether native NSGlassEffectView panes are active.
func (h *Host) Available() bool {
	return h != nil && h.available && !h.closed
}

// Sync updates, creates, or hides native glass panes to match surfaces.
func (h *Host) Sync(surfaces []Surface) {
	if !h.Available() {
		return
	}
	if h.lastSurfaces != nil && h.lastVisible == h.visible && slices.Equal(h.lastSurfaces, surfaces) {
		return
	}
	withoutAnimation(func() {
		seen := make(map[string]bool, len(surfaces))
		const nsWindowBelow = ^uintptr(0) // -1
		for _, s := range surfaces {
			seen[s.Key] = true
			show := h.visible && s.Visible && s.Rect.W >= 1 && s.Rect.H >= 1
			entry, exists := h.views[s.Key]
			if !show {
				if exists && !entry.hidden {
					msgSetBool(entry.view, selSetHidden, true)
					entry.hidden = true
					h.views[s.Key] = entry
				}
				continue
			}

			local := nsRect{
				Origin: nsPoint{X: float64(s.Rect.X), Y: float64(s.Rect.Y)},
				Size:   nsSize{Width: float64(s.Rect.W), Height: float64(s.Rect.H)},
			}
			pos := msgConvertRect(h.root, selConvertRectFromView, local, h.surface)
			radius := math.Max(0, float64(s.Radius))

			if !exists {
				v := msgInitRect(objcClass("NSGlassEffectView").Send(selAlloc), selInitWithFrame, pos)
				if v == 0 {
					continue
				}
				v.Send(selSetStyle, uintptr(Regular))
				msgSetFloat(v, selSetCornerRadius, radius)
				applyTint(v, s.Tint)
				h.root.Send(selAddSubviewPositionedRelative, v, nsWindowBelow, h.surface)
				v.Send(selRelease)
				h.views[s.Key] = glassEntry{view: v, frame: pos, radius: radius, tint: s.Tint, hidden: false}
				continue
			}

			if rectChanged(entry.frame, pos) {
				msgSetRect(entry.view, selSetFrame, pos)
				entry.frame = pos
			}
			if math.Abs(entry.radius-radius) > 0.25 {
				msgSetFloat(entry.view, selSetCornerRadius, radius)
				entry.radius = radius
			}
			if entry.tint != s.Tint {
				applyTint(entry.view, s.Tint)
				entry.tint = s.Tint
			}
			if entry.hidden {
				msgSetBool(entry.view, selSetHidden, false)
				entry.hidden = false
			}
			h.views[s.Key] = entry
		}

		for key, entry := range h.views {
			if seen[key] || entry.hidden {
				continue
			}
			msgSetBool(entry.view, selSetHidden, true)
			entry.hidden = true
			h.views[key] = entry
		}
	})
	h.lastVisible = h.visible
	h.lastSurfaces = append(h.lastSurfaces[:0], surfaces...)
}

// SetVisible hides or restores all managed native glass panes.
func (h *Host) SetVisible(visible bool) {
	if !h.Available() {
		return
	}
	if h.visible != visible {
		h.lastSurfaces = nil
	}
	h.visible = visible
	if visible {
		return
	}
	withoutAnimation(func() {
		for key, entry := range h.views {
			if entry.hidden {
				continue
			}
			msgSetBool(entry.view, selSetHidden, true)
			entry.hidden = true
			h.views[key] = entry
		}
	})
}

// Close removes all managed native glass panes from the window.
func (h *Host) Close() {
	if h == nil || !h.available || h.closed {
		return
	}
	h.closed = true
	withoutAnimation(func() {
		for _, entry := range h.views {
			if entry.view != 0 {
				entry.view.Send(selRemoveFromSuperview)
			}
		}
	})
	h.views = nil
	h.lastSurfaces = nil
}
