package views

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// sourceDraft is the 数据源 page's "新增数据源" form. It lives in the app
// state so the fields keep their text while the view rebuilds. Its choices
// are stable IDs, which the labels of the current language name.
type sourceDraft struct {
	open     bool
	name     string
	kind     string
	layer    string
	interval string
	url      string
	artist   string
	note     string
	err      string
	// seg holds the indexes the segmented controls of kind, layer and
	// interval bind, kept here so their pointers stay put between frames.
	seg [3]int
}

var (
	sourceKindIDs     = []string{string(domain.SourceOfficialSite), string(domain.SourceRSS)}
	sourceLayerIDs    = []string{domain.LayerLive, domain.LayerNews}
	sourceIntervalIDs = []string{"6h", "12h", "24h", "0"}
)

func newSourceDraft() sourceDraft {
	return sourceDraft{kind: sourceKindIDs[0], layer: sourceLayerIDs[0], interval: "12h"}
}

func sourceKindLabel(id string) string {
	if id == string(domain.SourceRSS) {
		return locales.SourceKindRssOption()
	}
	return locales.SourceKindWebsiteOption()
}

func sourceLayerLabel(id string) string {
	if id == domain.LayerNews {
		return locales.SourceLayerNewsOption()
	}
	return locales.SourceLayerLiveOption()
}

func sourceIntervalLabel(id string) string {
	if id == "0" {
		return locales.SourcesIntervalManual()
	}
	return id
}

func parseSourceInterval(s string) time.Duration {
	switch s {
	case "6h":
		return 6 * time.Hour
	case "12h":
		return 12 * time.Hour
	case "24h":
		return 24 * time.Hour
	}
	return 0
}

// sourceFormView is the folded-out form of the 数据源 page: a label column
// on the left, and on the right either a segmented choice or a text field
// sized to what it holds, so choosing and typing read apart.
func (a *App) sourceFormView(c *ui.Context) {
	f := &a.sourceForm
	preferenceGroup(c, locales.SourcesAdd(), func() {
		if iconButton(c, icons.Clear, locales.CommonCancel(), false, false).Clicked() {
			f.open = false
		}
	}, func() {
		codeText(c, locales.SourceFormNote(), theme.FontCaption).TextColor(theme.TextSecondary).LineHeight(theme.LineBody).Margin(6, 0, 0, 0)
		formSection(c, func() {
			preferenceRow(c, locales.FieldKind(), "", func() {
				segChoice(c, &f.kind, &f.seg[0], sourceKindIDs, sourceKindLabel, locales.FieldKind())
			})
			preferenceRow(c, locales.FieldUrl(), "", func() {
				ui.Column(c).Gap(5).Grow(1).Shrink(1).Children(func() {
					settingInput(c, "url", &f.url, 460, locales.FieldUrl(), "https://").Font(theme.FontMono).AutoFocus()
					help := locales.SourceFormHelpWebsite()
					if f.kind == string(domain.SourceRSS) {
						help = locales.SourceFormHelpRss()
					}
					caption(c, help)
				})
			})
			preferenceRow(c, locales.FieldName(), "", func() {
				settingInput(c, "name", &f.name, 300, locales.FieldName(), locales.FieldNamePlaceholder())
			})
		})
		formSection(c, func() {
			preferenceRow(c, locales.FieldLayer(), "", func() {
				ui.Row(c).Gap(12).AlignItems(ui.Center).Shrink(1).Children(func() {
					segChoice(c, &f.layer, &f.seg[1], sourceLayerIDs, sourceLayerLabel, locales.FieldLayer())
					hint := locales.SourceLayerLiveHint()
					if f.layer == domain.LayerNews {
						hint = locales.SourceLayerNewsHint()
					}
					caption(c, hint).Shrink(1)
				})
			})
			preferenceRow(c, locales.FieldInterval(), "", func() {
				segChoice(c, &f.interval, &f.seg[2], sourceIntervalIDs, sourceIntervalLabel, locales.FieldInterval())
			})
		})
		formSection(c, func() {
			preferenceRow(c, locales.FieldArtist(), locales.FieldOptional(), func() {
				settingInput(c, "artist", &f.artist, 240, locales.FieldArtistOptional(), locales.FieldArtistPlaceholder())
			})
			preferenceRow(c, locales.FieldNote(), locales.FieldOptional(), func() {
				settingInput(c, "note", &f.note, 460, locales.FieldNoteOptional(), locales.FieldNotePlaceholder())
			})
		})
		ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(14, 0, 0, 0).Children(func() {
			ui.Column(c).Gap(3).Grow(1).Shrink(1).Children(func() {
				if f.err != "" {
					ui.Text(c, f.err).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).LineHeight(theme.LineBody).TextColor(theme.DestructiveText)
				}
				caption(c, locales.SourceFormAfter())
			})
			if cancelButton(c).Clicked() {
				f.open = false
			}
			if primaryButton(c, locales.SourceFormAdd()).Clicked() {
				a.addSource(c)
			}
		})
	})
}

// formSection is a block of form lines separated by whitespace.
func formSection(c *ui.Context, lines func()) {
	ui.Column(c).Padding(8, 0).Children(lines)
}

// segChoice is a segmented control over stable IDs: idx is the index it
// binds, kept beside *sel so its pointer is stable.
func segChoice(c *ui.Context, sel *string, idx *int, ids []string, label func(string) string, aria string) {
	*idx = 0
	labels := make([]string, len(ids))
	for i, id := range ids {
		labels[i] = label(id)
		if id == *sel {
			*idx = i
		}
	}
	segmentedChoice(c, idx, labels, aria, nil)
	*sel = ids[*idx]
}

// draftSource validates the form and builds the source it names.
func (a *App) draftSource() (domain.SourceConfig, error) {
	f := &a.sourceForm
	name := strings.TrimSpace(f.name)
	rawURL := strings.TrimSpace(f.url)
	switch {
	case name == "":
		return domain.SourceConfig{}, errors.New(locales.SourceErrName())
	case !strings.HasPrefix(rawURL, "https://") && !strings.HasPrefix(rawURL, "http://"):
		return domain.SourceConfig{}, errors.New(locales.SourceErrUrl())
	}
	return domain.SourceConfig{
		ID:       a.sourceID(rawURL),
		Name:     name,
		Kind:     domain.SourceKind(f.kind),
		URL:      rawURL,
		Enabled:  true,
		Interval: parseSourceInterval(f.interval),
		Artist:   strings.TrimSpace(f.artist),
		Note:     strings.TrimSpace(f.note),
		Layer:    f.layer,
	}, nil
}

// addSource validates the form, appends the source to the configuration
// and the scheduler, and syncs it once.
func (a *App) addSource(c *ui.Context) {
	f := &a.sourceForm
	src, err := a.draftSource()
	if err != nil {
		f.err = err.Error()
		return
	}
	name := src.Name
	// Add in memory first: the source works for this run even if writing
	// the configuration fails, as removing one does.
	a.opt.Config.Sources = append(a.opt.Config.Sources, src)
	a.opt.Scheduler.Add(src)
	f.open = false
	f.err = ""
	*f = newSourceDraft()
	a.Refresh(src.ID)
	if a.opt.AddSource == nil {
		c.Toast(locales.SourceAddedVolatile(name))
		return
	}
	file, err := a.opt.AddSource(src)
	if err != nil {
		c.Toast(locales.SourceAddedError(name, err.Error()))
		return
	}
	a.opt.Config.Path = file
	c.Toast(locales.SourceAdded(name))
}

// sourceID makes a unique id from the URL's host and last path segment,
// as sources.yaml writes them: example-com-live, example-com-live-2.
func (a *App) sourceID(rawURL string) string {
	base := "source"
	if u, err := url.Parse(rawURL); err == nil {
		host := sourceSlug(strings.TrimPrefix(strings.ToLower(u.Host), "www."))
		last := sourceSlug(path.Base(strings.TrimRight(u.Path, "/")))
		switch {
		case host != "" && last != "" && last != ".":
			base = host + "-" + last
		case host != "":
			base = host
		}
	}
	taken := map[string]bool{}
	for _, s := range a.opt.Config.Sources {
		taken[s.ID] = true
	}
	if a.opt.Scheduler != nil {
		for _, st := range a.opt.Scheduler.Statuses() {
			taken[st.Config.ID] = true
		}
	}
	id := base
	for i := 2; taken[id]; i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	return id
}

// sourceSlug keeps the ASCII letters and digits of s, joining words with
// one dash; Japanese names leave nothing, which sourceID fills in.
func sourceSlug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case b.Len() > 0 && !dash:
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
