package views

import (
	"log"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/theme"
	"livedoki/locales"
	"livedoki/resources/appicons"
)

// appIconSize is the side of an icon in the App 图标 card.
const (
	appIconSize = 56
)

// appIconName is the name an icon reads by, under it and for assistive
// technologies.
func appIconName(key string) string {
	switch key {
	case appicons.Chorus:
		return locales.SettingsAppIconChorus()
	case appicons.Ticket:
		return locales.SettingsAppIconTicket()
	case appicons.Showday:
		return locales.SettingsAppIconShowday()
	}
	return locales.SettingsAppIconDefault()
}

func (a *App) iconThumb(key string) *ui.Bitmap {
	if b, ok := a.iconThumbs[key]; ok {
		return b
	}
	b, err := ui.DecodeBitmap(appicons.Thumb(key))
	if err != nil {
		log.Printf("app icon %s: %v", key, err)
	}
	a.iconThumbs[key] = b // nil too: decoded once
	return b
}

// appIconGrid is the Settings Appearance sectioned card of app icons:
// every icon whole at 56 pt with its name, the chosen one ringed in coral.
// A click applies the icon now and for good.
func (a *App) appIconGrid(c *ui.Context) {
	sectionGroup(c, locales.SettingsAppIcon(), nil, func() {
		a.settingsCard(c).FillWidth().Padding(16).Gap(12).Children(func() {
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Start).Wrap().Children(func() {
				for _, key := range appicons.Keys {
					a.appIconTile(c, key)
				}
			})
			if a.appIconFailed {
				ui.Text(c, locales.SettingsAppIconFailed()).FontSize(theme.FontCaption).
					TextColor(theme.CoralText).Margin(2, 4, 0, 4)
			}
		})
	})
}

func (a *App) appIconTile(c *ui.Context, key string) {
	name := appIconName(key)
	chosen := a.appIcon == key
	b := ui.ButtonBase(c.Key("appicon:"+key)).Grow(1).MinWidth(116).Padding(12, 8, 10).Radius(theme.CardRadius).
		Label(name).Tooltip(name).Selected(chosen)
	targetBG := theme.CardSurface
	targetBD := theme.PaperRim
	switch {
	case chosen:
		targetBG = theme.Hover
		targetBD = theme.Action
	case b.Pressed():
		targetBG = theme.Pressed
	case b.Hovered():
		targetBG = theme.Hover
	}
	// A layout border changes both the flex basis and the caption baseline.
	// Paint the ring inside the tile and keep the whole grid stationary.
	rim := b.AnimateColor("tile-bd", targetBD, colorAnimFast())
	b.Background(b.AnimateColor("tile-bg", targetBG, colorAnimFast())).Border(1, rim)
	if chosen {
		b.InsetShadow(0, 0, 0, 0.5, rim)
	}
	if b.Children(func() {
		ui.Column(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if bmp := a.iconThumb(key); bmp != nil {
				ui.Image(c, bmp).Fit(ui.Contain).Size(appIconSize, appIconSize).Shrink(0)
			}
			t := ui.Text(c, name).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).SingleLine()
			if chosen {
				t.TextColor(theme.CoralText)
			} else {
				t.TextColor(theme.TextSecondary)
			}
		})
	}).Clicked() && !chosen {
		a.setAppIcon(key)
	}
}

func (a *App) setAppIcon(key string) {
	a.appIcon, a.appIconFailed = key, false
	if a.opt.SetAppIcon == nil {
		return
	}
	a.opt.SetAppIcon(key, func(err error) {
		if err == nil {
			return
		}
		log.Printf("app icon %s: %v", key, err)
		a.opt.Post(func() {
			if a.appIcon == key { // not a later choice's
				a.appIconFailed = true
			}
		})
	})
}
