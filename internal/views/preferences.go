package views

import (
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// Both language entry points bind the stored preference, including the
// empty ID for following the system, not just the resolved language.
func languageLabel(id string) string {
	if id == "" {
		return locales.LangFollowSystem()
	}
	return i18n.Autonym(id)
}

func languageIDs() []string { return append([]string{""}, localeChoices...) }

// Panels share their surface with menus and confirmations. MyGo handles
// anchoring, dismissal, keyboard navigation and modal focus.
func panelSurface(p ui.Element) ui.Element {
	return panelSurfaceGlass(p, false)
}

func panelSurfaceGlass(p ui.Element, glass bool) ui.Element {
	if glass {
		return p.Material(theme.FloatingControlMaterial()).Radius(theme.CardRadius).
			InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
			Border(1, theme.FloatingEdge).
			Shadow(0, 10, 28, -4, theme.ShadowFloat).Clip()
	}
	return p.Background(theme.CloudWhite).Radius(theme.CardRadius).
		Border(1, theme.PaperRim).Shadow(0, 8, 24, -2, theme.ShadowFloat)
}

func preferencesPopup(c *ui.Context, anchor ui.Element, open *bool, build func()) ui.Element {
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		panelSurfaceGlass(panel, !c.Preferences().ReduceTransparency).
			Margin(5, 0, 0, 0).Padding(6).Transition(popoverTransition())
		build()
	})
}

// optionRow works on native select items, radio buttons and action rows.
// A highlight for keyboard travel never obscures the actual choice.
func optionRow(row ui.Element, selected, highlighted bool) ui.Element {
	row.FillWidth().Height(theme.ControlH).Padding(0, 9).Gap(8).
		AlignItems(ui.Center).Justify(ui.Start).Radius(theme.Radius - 2)
	switch {
	case row.Pressed():
		row.Background(theme.Pressed)
	case selected:
		row.Background(theme.SelectedBg)
	case highlighted || row.Hovered():
		row.Background(theme.Hover)
	}
	return row
}

func optionText(c *ui.Context, label string, selected bool) ui.Element {
	t := ui.Text(c, label).FontSize(theme.FontBody).SingleLine().Shrink(1)
	if selected {
		t.FontWeight(theme.WeightMedium).TextColor(theme.CoralText)
	}
	return t
}

func fieldStyle(b ui.Element, active bool) ui.Element {
	b.Height(32).Radius(theme.RadiusSM).Padding(0, 10).Background(theme.CloudWhite).Border(1, theme.ControlBorder)
	switch {
	case active || b.Focused():
		b.BorderColor(theme.Action).InsetShadow(0, 0, 0, 0.5, theme.Action)
	case b.Hovered():
		b.Background(theme.Hover)
	}
	return b
}

func settingInput(c *ui.Context, id string, value *string, width float32, label, placeholder string) ui.Element {
	b := ui.TextInputBase(c.Key(id), value).Width(width).MaxWidthPercent(100).
		FontSize(theme.FontBody).Label(label).Placeholder(placeholder)
	return fieldStyle(b, false)
}

// Preference groups use the same label column for controls and read-only
// values. Optional annotations sit below the label, outside the field.
func preferenceRow(c *ui.Context, label, note string, value func()) {
	ui.Row(c).Gap(12).Padding(6, 0).MinHeight(theme.ControlH + 12).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Width(theme.SettingLabelW).Shrink(0).Gap(1).Padding(6, 0, 0, 0).Children(func() {
			ui.Text(c, label).FontSize(theme.FontBody)
			if note != "" {
				caption(c, note)
			}
		})
		ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Gap(10).AlignItems(ui.Center).MinHeight(theme.ControlH).Children(value)
	})
}

// preferenceGroup uses a frameless section heading over a soft floating card (13-C).
func preferenceGroup(c *ui.Context, title string, aside, content func()) ui.Element {
	return sectionGroup(c, title, aside, func() {
		softCard(c).FillWidth().Padding(14, 18, 16).Children(content)
	})
}

func actionButton(c *ui.Context, label string, primary bool, icon icons.Name, disabled bool) ui.Element {
	variant := btnSecondary
	if primary {
		variant = btnPrimary
	}
	return pillButton(c, label, variant, btnMD, icon, disabled)
}

func primaryButton(c *ui.Context, label string) ui.Element {
	return pillButton(c, label, btnPrimary, btnMD, "", false)
}

func destructiveButton(c *ui.Context, label string) ui.Element {
	return pillButton(c, label, btnDestructive, btnMD, "", false)
}

func cancelButton(c *ui.Context) ui.Element {
	return pillButton(c, locales.CommonCancel(), btnSecondary, btnMD, "", false)
}

// Destructive actions require an explicit choice with cold crimson confirmation. Focus Cancel first.
func (a *App) confirmRemoval(c *ui.Context, open *bool, name string) bool {
	return confirmRemovalGlass(c, open, name, a.usesGlassVisual())
}

func confirmRemoval(c *ui.Context, open *bool, name string) bool {
	return confirmRemovalGlass(c, open, name, !c.Preferences().ReduceTransparency)
}

func confirmRemovalGlass(c *ui.Context, open *bool, name string, glass bool) bool {
	confirmed := false
	ui.DialogBase(c, open, func(back, panel ui.Element) {
		title, message := locales.SourcesDeleteTitle(name), locales.SourcesDeleteBody()
		back.Background(theme.InkCharcoal.Alpha(0.22)).Transition(scrimTransition())
		if glass {
			panel.Material(theme.FloatingPanelMaterial()).Radius(theme.RadiusXL).
				InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
				Border(1, theme.FloatingEdge).
				Shadow(0, 16, 40, -6, theme.ShadowFloat).Clip()
		} else {
			panelSurface(panel).Radius(theme.RadiusXL)
		}
		panel.Width(380).Padding(20).Gap(12).
			Role(ui.RoleAlertDialog).Label(title).Description(message).
			Transition(dialogTransition())
		ui.Text(c, title).FontSize(theme.FontTitleSm).FontWeight(theme.WeightSemi).LineHeight(theme.LineTight)
		settingsValue(c, message)
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if cancelButton(c).AutoFocus().Clicked() {
				*open = false
			}
			if destructiveButton(c, locales.CommonDelete()).Clicked() {
				confirmed, *open = true, false
			}
		})
	})
	return confirmed
}
