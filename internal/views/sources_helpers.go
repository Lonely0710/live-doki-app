package views

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/avatar"
	"livedoki/internal/crawler"
	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/normalize"
	"livedoki/internal/theme"
	"livedoki/locales"
)

func kindLabel(k domain.SourceKind) string {
	switch k {
	case domain.SourceDemo:
		return locales.SourcesKindDemo()
	case domain.SourceRSS:
		return locales.SourcesKindRss()
	case domain.SourceOfficialSite:
		return locales.SourcesKindWebsite()
	case domain.SourceAPI:
		return locales.SourcesKindApi()
	}
	return string(k)
}

// layerName is the tag beside a source's title: what the source watches.
func layerName(src domain.SourceConfig) string {
	switch src.Layer {
	case domain.LayerLive:
		return locales.SourcesLayerLive()
	case domain.LayerNews:
		return locales.SourcesLayerNews()
	}
	return ""
}

// everyLabel is the compact interval under a source's sync button.
func everyLabel(src domain.SourceConfig) string {
	if src.Interval <= 0 {
		return locales.SourcesIntervalManual()
	}
	return locales.SourcesIntervalEvery(intervalShort(src.Interval))
}

func intervalShort(d time.Duration) string {
	if d%time.Hour == 0 {
		return fmt.Sprintf("%dh", int(d/time.Hour))
	}
	if d%time.Minute == 0 {
		return fmt.Sprintf("%dm", int(d/time.Minute))
	}
	return d.String()
}

func shortDuration(d time.Duration) string {
	if d%time.Hour == 0 {
		return locales.SourcesIntervalHours(int(d / time.Hour))
	}
	return locales.SourcesIntervalMinutes(int(d / time.Minute))
}

func stateLabel(st crawler.SourceStatus) (string, ui.Color, icons.Name) {
	switch {
	case !st.Config.Enabled:
		return locales.SourcesStateOff(), theme.TextSecondary, icons.Suspended
	case st.State == domain.SyncRunning:
		return locales.SyncRunning(), theme.StatusInfo, icons.Sync
	case st.State == domain.SyncFailed && !st.Next.IsZero():
		return locales.SourcesStateFailedRetry(), theme.StatusError, icons.RowRetry
	case st.State == domain.SyncFailed:
		return locales.SourcesStateFailed(), theme.StatusError, icons.SyncFailed
	case st.State == domain.SyncSucceeded && len(st.Warnings) > 0:
		return locales.SourcesStateCheck(), theme.StatusWarning, icons.RowCheck
	case st.State == domain.SyncSucceeded && st.Health.Candidates > 0 && st.Health.Selected == 0 && st.LastRun.New+st.LastRun.Updated == 0:
		return locales.SourcesStateFiltered(), theme.TextSecondary, icons.Filtered
	case st.State == domain.SyncSucceeded && st.Config.Kind == domain.SourceAPI && st.Health.Candidates == 0:
		return locales.SourcesStateEmpty(), theme.TextSecondary, icons.Empty
	case st.State == domain.SyncSucceeded && st.LastRun.NotModified:
		return locales.SourcesStateOkUnchanged(), theme.StatusSuccess, icons.Synced
	case st.State == domain.SyncSucceeded:
		return locales.SourcesStateOk(), theme.StatusSuccess, icons.Synced
	}
	return locales.SourcesStateWaiting(), theme.TextSecondary, icons.Sync
}

// sourceGroup is one artist's sources, or the sources without an artist.
type sourceGroup struct {
	key        string
	artistID   string
	artistName string
	statuses   []crawler.SourceStatus
}

// sourceGroups groups the sources by artist in configuration order. A
// source naming an artist the configuration does not list still gets its
// own block, under the written name.
func (a *App) sourceGroups(sts []crawler.SourceStatus) []sourceGroup {
	var out []sourceGroup
	index := map[string]int{}
	for _, st := range sts {
		key, id, name := "other", "", locales.SourcesOther()
		if foundID, foundName, ok := a.sourceArtist(st.Config); ok {
			key, id, name = "artist:"+foundID, foundID, foundName
		} else if st.Config.Artist != "" {
			key = "name:" + normalize.Key(st.Config.Artist)
			id = avatar.ArtistID(domain.Artist{Name: st.Config.Artist})
			name = st.Config.Artist
		}
		at, ok := index[key]
		if !ok {
			at = len(out)
			index[key] = at
			out = append(out, sourceGroup{key: key, artistID: id, artistName: name})
		}
		out[at].statuses = append(out[at].statuses, st)
	}
	return out
}

func groupCounts(sts []crawler.SourceStatus) (ok, failed, off, check int) {
	for _, st := range sts {
		switch {
		case !st.Config.Enabled:
			off++
		case st.State == domain.SyncFailed:
			failed++
		case st.State == domain.SyncSucceeded && len(st.Warnings) > 0:
			check++
		case st.State == domain.SyncSucceeded:
			ok++
		}
	}
	return ok, failed, off, check
}

// sourceSwitch keeps the source list and the demo setting in sync using the
// unified Liquid Glass switch control.
func (a *App) sourceSwitch(c *ui.Context, id, label string, enabled bool) {
	on := a.srcOn[id]
	if on == nil {
		on = new(bool)
		a.srcOn[id] = on
	}
	*on = enabled
	liquidSwitchControl(c, "enable:"+id, on, label, theme.Action, theme.InkCharcoal.Alpha(0.11), theme.ControlBorder, false)
	if *on != enabled {
		a.opt.Scheduler.SetEnabled(id, *on)
		if *on {
			a.Refresh(id)
		}
	}
}

// sourceArtist is the configured artist whose own site a source is.
func (a *App) sourceArtist(src domain.SourceConfig) (id, name string, ok bool) {
	if src.Artist == "" {
		return "", "", false
	}
	key := normalize.Key(src.Artist)
	for _, ar := range a.opt.Config.Artists {
		if normalize.Key(ar.Name) == key {
			return avatar.ArtistID(ar), ar.Name, true
		}
		for _, al := range ar.Aliases {
			if normalize.Key(al) == key {
				return avatar.ArtistID(ar), ar.Name, true
			}
		}
	}
	return "", "", false
}

// removeSource deletes a source from the scheduler, the catalog and the
// configuration file.
func (a *App) removeSource(c *ui.Context, src domain.SourceConfig) {
	name := src.DisplayName(lang())
	a.opt.Scheduler.Remove(src.ID)
	delete(a.srcOn, src.ID)
	delete(a.sourceOff, src.ID)
	delete(a.deleteOpen, src.ID)
	srcs := a.opt.Config.Sources[:0:0]
	for _, s := range a.opt.Config.Sources {
		if s.ID != src.ID {
			srcs = append(srcs, s)
		}
	}
	a.opt.Config.Sources = srcs
	if a.opt.RemoveSource == nil {
		c.Toast(locales.SourcesDeletedVolatile(name))
		return
	}
	path, err := a.opt.RemoveSource(src.ID)
	if err != nil {
		c.Toast(locales.SourcesDeletedError(name, err.Error()))
		return
	}
	a.opt.Config.Path = path
	c.Toast(locales.SourcesDeleted(name))
}
