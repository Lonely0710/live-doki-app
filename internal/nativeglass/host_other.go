//go:build !darwin

package nativeglass

import "github.com/egoist/mygo"

// Host is a no-op glass host on platforms without AppKit NSGlassEffectView.
type Host struct{}

// Supported reports whether macOS provides AppKit NSGlassEffectView.
func Supported() bool { return false }

// PinLightAppearance is a no-op on non-darwin platforms.
func PinLightAppearance(*mygo.Window) {}

// Attach returns an unavailable host on non-darwin platforms.
func Attach(*mygo.Window) *Host { return &Host{} }

// Available always reports false on non-darwin platforms.
func (*Host) Available() bool { return false }

// Sync is a no-op on non-darwin platforms.
func (*Host) Sync([]Surface) {}

// SetVisible is a no-op on non-darwin platforms.
func (*Host) SetVisible(bool) {}

// Close is a no-op on non-darwin platforms.
func (*Host) Close() {}
