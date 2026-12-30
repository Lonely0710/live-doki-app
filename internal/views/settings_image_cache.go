package views

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// Use decimal units, as in the updater and Finder.
func imageCacheSize(n int64) string {
	if n < 1000 {
		return fmt.Sprintf("%d B", n)
	}
	size, unit := float64(n)/1000, "KB"
	for _, next := range []string{"MB", "GB", "TB"} {
		if size < 999.95 {
			break
		}
		size, unit = size/1000, next
	}
	return fmt.Sprintf("%.1f %s", size, unit)
}

func (a *App) settingsImageCache(c *ui.Context) {
	a.settingsSectionCard(c, locales.SettingsImageCache(), func() {
		body := ui.Column(c.Key("image-cache")).FillWidth().Padding(10, 18, 12).Gap(12)
		confirm := ui.Local(body, "confirm", func() bool { return false })
		state := a.imageCache
		disabled := state.Busy || state.Total() == 0
		if disabled {
			*confirm = false
		}
		if *confirm {
			c.OnWindowShortcut(0, ui.KeyEscape, func() { *confirm = false })
		}
		body.Children(func() {
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				switch {
				case state.Ready:
					ui.Text(c, imageCacheSize(state.Total())).Font(theme.FontMono).FontSize(theme.FontTitleMd).
						FontWeight(theme.WeightSemi).TextColor(theme.InkCharcoal).SingleLine()
					ui.Text(c, locales.SettingsImageCacheUsage()).FontSize(theme.FontCaption).TextColor(theme.TextSecondary)
				case state.Failed || state.Busy:
					ui.Text(c, locales.SettingsImageCacheUnavailable()).FontSize(theme.FontBody).TextColor(theme.DestructiveText)
				default:
					ui.Text(c, locales.SettingsImageCacheReading()).FontSize(theme.FontBody).TextColor(theme.TextSecondary)
				}
				ui.Spacer(c)
				// Keep Cancel at the original button's position so a double click cannot confirm.
				if *confirm {
					pillButton(c.Key("cancel"), locales.CommonCancel(), btnSecondary, btnMD, "", false).
						OnClick(func() { *confirm = false })
				} else {
					label := locales.SettingsImageCacheClear()
					if state.Busy {
						label = locales.SettingsImageCacheClearing()
					}
					pillButton(c.Key("clear"), label, btnSecondary, btnMD, icons.CacheBroom, disabled).
						OnClick(func() { *confirm = true })
				}
			})
			imageCacheBreakdown(c, state)
			switch {
			case *confirm:
				ui.Row(c.Key("confirmation")).FillWidth().Gap(16).AlignItems(ui.Center).
					BorderWidth(1, 0, 0, 0).BorderColor(theme.PaperRim).Padding(12, 0, 0).Children(func() {
					ui.Text(c, locales.SettingsImageCacheExplanation()).FontSize(theme.FontBody).
						TextColor(theme.TextSecondary).Grow(1).Shrink(1).MinWidth(0)
					pillButton(c.Key("confirm"), locales.SettingsImageCacheConfirm(), btnDestructive, btnMD, "", false).
						OnClick(func() {
							*confirm = false
							a.clearImageCache()
						})
				})
			case state.Ready && state.Failed:
				ui.Text(c, locales.SettingsImageCacheFailed()).FontSize(theme.FontCaption).TextColor(theme.DestructiveText)
			case state.Cleared:
				ui.Text(c, locales.SettingsImageCacheCleared()).FontSize(theme.FontCaption).
					TextColor(theme.StatusSuccess.Mix(theme.InkCharcoal, 0.48))
			}
		})
	})
}

func imageCacheBreakdown(c *ui.Context, state imageCacheState) {
	parts := [...]struct {
		label string
		bytes int64
		color ui.Color
	}{
		{locales.SettingsAvatars(), state.Avatars, theme.LiveCoral},
		{locales.SettingsImageCacheBrands(), state.Brands, theme.StatusWarning},
		{locales.SettingsImageCacheWall(), state.Wall, theme.StatusInfo},
	}
	ui.Box(c).FillWidth().Height(9).Draw(func(p *ui.Painter, r ui.Rect) {
		total := state.Total()
		if !state.Ready || total == 0 {
			p.Fill(r, theme.SurfaceMuted, r.H/2)
			return
		}
		p.Clip(r, r.H/2, func() {
			var used int64
			for _, part := range parts {
				if part.bytes == 0 {
					continue
				}
				x := r.W * float32(used) / float32(total)
				used += part.bytes
				w := r.W*float32(used)/float32(total) - x
				if used < total {
					w -= min(2, w/4)
				}
				p.Fill(ui.Rect{X: r.X + x, Y: r.Y, W: w, H: r.H}, part.color, 0)
			}
		})
	})
	ui.Row(c).FillWidth().Gap(12).Justify(ui.SpaceBetween).Wrap().Children(func() {
		for _, part := range parts {
			// Wrap whole entries so each size stays with its label.
			ui.Row(c).Shrink(0).Gap(7).AlignItems(ui.Center).Children(func() {
				dot := part.color
				if !state.Ready || part.bytes == 0 {
					dot = theme.MistGray
				}
				ui.Box(c).Size(8, 8).Radius(4).Background(dot).Shrink(0)
				ui.Text(c, part.label).FontSize(theme.FontCaption).TextColor(theme.TextSecondary).SingleLine()
				value := "—"
				if state.Ready {
					value = imageCacheSize(part.bytes)
				}
				ui.Text(c, value).Font(theme.FontMono).FontSize(theme.FontBody).
					FontWeight(theme.WeightMedium).TextColor(theme.InkCharcoal).SingleLine()
			})
		}
	})
}
