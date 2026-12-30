package dedup

import (
	"slices"
	"sort"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/parser"
	"livedoki/locales"
)

// Options configure a build.
type Options struct {
	Artists     []domain.Artist            // configured names and aliases
	SourceNames map[string]string          // source ID → display name
	Include     func(sourceID string) bool // nil includes every source
	Locale      string                     // UI language of derived notes; "" is zh-Hans
}

// Result is the merged calendar.
type Result struct {
	Events        []domain.PublicEvent
	Rounds        []domain.PublicTicketRound
	Artists       []domain.Artist
	Venues        []domain.Venue
	Announcements []domain.PublicAnnouncement
	Entries       []domain.Entry
}

type builder struct {
	confirmedSlots map[*domain.PublicEvent]*domain.Clock
	parsed         ParseCache
	opt            Options
	artists        *normalize.Artists
	events         []*domain.PublicEvent
	eventsByDate   map[domain.Date][]*domain.PublicEvent
	eventsByID     map[string]*domain.PublicEvent
	rounds         []*domain.PublicTicketRound
	roundBy        map[string][]*domain.PublicTicketRound
	venues         map[string]*domain.Venue
}

// Build reads every announcement oldest first and merges what they say.
// Later announcements fill in what earlier ones left out; when they
// contradict an earlier one the newer value wins and the old one stays in
// the record's Changes.
func Build(anns []domain.PublicAnnouncement, opt Options) Result {
	return ParseCache(nil).Build(anns, opt)
}

// ParseCache keeps one read-only parse per announcement across successive
// snapshots. The owning catalog serializes builds. A nil cache disables reuse.
type ParseCache map[string]struct {
	input  parser.Input
	result parser.Result
}

func (c ParseCache) parse(id string, in parser.Input) parser.Result {
	if c == nil || in.Published.IsZero() {
		return parser.Parse(in)
	}
	entry, ok := c[id]
	prev := entry.input
	if ok && prev.Title == in.Title && prev.Text == in.Text && prev.Published == in.Published &&
		prev.Schedule == in.Schedule && prev.Locale == in.Locale && slices.Equal(prev.ArtistHints, in.ArtistHints) {
		return entry.result
	}
	entry.input, entry.result = in, parser.Parse(in)
	c[id] = entry
	return entry.result
}

// Build always merges in publication order, including after source changes.
func (c ParseCache) Build(anns []domain.PublicAnnouncement, opt Options) Result {
	b := &builder{
		confirmedSlots: make(map[*domain.PublicEvent]*domain.Clock),
		parsed:         c,
		opt:            opt,
		artists:        normalize.NewArtists(opt.Artists),
		eventsByDate:   map[domain.Date][]*domain.PublicEvent{},
		eventsByID:     map[string]*domain.PublicEvent{},
		roundBy:        map[string][]*domain.PublicTicketRound{},
		venues:         map[string]*domain.Venue{},
	}
	var used []domain.PublicAnnouncement
	sorted := append([]domain.PublicAnnouncement(nil), anns...)
	sort.SliceStable(sorted, func(i, j int) bool { return published(sorted[i]).Before(published(sorted[j])) })
	for _, a := range sorted {
		if opt.Include != nil && !opt.Include(a.SourceID) {
			continue
		}
		if a.ID == "" {
			a.ID = normalize.ID("n-", key(a))
		}
		used = append(used, a)
		b.read(a)
	}
	b.linkRounds(used)

	var res Result
	res.Announcements = append(used, b.applyChecks(used)...)
	b.trimResolvedNotes()
	res.Announcements = append(res.Announcements, b.linkPosts(res.Announcements)...)
	for _, e := range b.events {
		res.Events = append(res.Events, *e)
	}
	for _, r := range b.rounds {
		res.Rounds = append(res.Rounds, *r)
	}
	res.Artists = b.artists.All()
	for _, v := range b.venues {
		res.Venues = append(res.Venues, *v)
	}
	sort.Slice(res.Venues, func(i, j int) bool { return res.Venues[i].Name < res.Venues[j].Name })
	res.Entries = Entries(res.Events, res.Rounds, res.Artists, opt.SourceNames, opt.Locale)
	return res
}

// msgs says the notes and change fields in the build's language.
func (b *builder) msgs() locales.Messages { return locales.In(b.opt.Locale) }

func (b *builder) read(a domain.PublicAnnouncement) {
	when := published(a)
	res := b.parsed.parse(a.ID, parser.Input{Title: a.Title, Text: a.RawText, ArtistHints: a.ArtistHints, Published: when, Schedule: a.Schedule, Locale: b.opt.Locale})
	if len(res.Events) == 0 && len(res.Rounds) == 0 {
		return
	}
	names := res.Artists
	guessed := res.ArtistGuessed
	if len(names) == 0 || guessed {
		if found := b.artists.Find(a.Title); len(found) > 0 {
			names, guessed = nil, false
			for _, f := range found {
				names = append(names, f.Name)
			}
		}
	}
	var artistIDs []string
	for _, n := range names {
		if ar := b.artists.Resolve(n); ar != nil {
			artistIDs = appendUnique(artistIDs, ar.ID)
		}
	}
	var annNotes []string
	if guessed {
		annNotes = append(annNotes, b.msgs().NoteArtistGuessed())
	}
	if len(artistIDs) == 0 {
		annNotes = append(annNotes, b.msgs().NoteArtistUnknown())
	}
	annNotes = append(annNotes, res.Notes...)

	var touched []string
	only := confirmedAppearance(a.Checks, res.Events)
	for _, pe := range res.Events {
		if only != nil && pe.Date != only.Date && pe.Venue == only.Venue {
			continue
		}
		if shared := b.sharedListing(a, pe, artistIDs); len(shared) > 0 {
			touched = appendUnique(touched, shared...)
			continue
		}
		// A notice containing multiple distinct performances is not a
		// correction to a previously seen evening-only notice.
		multi := pe.StartAt != nil && slices.ContainsFunc(res.Events, func(other parser.Event) bool {
			return other.Date == pe.Date && other.StartAt != nil && *other.StartAt != *pe.StartAt && venueMatch(pe.Venue, other.Venue)
		})
		e := b.mergeEvent(a, when, pe, artistIDs, annNotes, multi)
		if a.Schedule && pe.Venue != "" && !multi && len(artistIDs) == 1 && len(annNotes) == 0 && len(pe.Notes) == 0 && venueMatch(pe.Venue, e.VenueName) {
			if pe.StartAt != nil || b.confirmedSlots[e] == nil {
				b.confirmedSlots[e] = pe.StartAt
			}
		}
		if len(a.Edits) > 0 {
			e.Changes = append(e.Changes, b.edits(a, eventKey(pe))...)
		}
		touched = appendUnique(touched, e.ID)
	}
	for _, pr := range res.Rounds {
		scope := b.roundScope(pr.Name, touched)
		if len(pr.ShowDates) > 0 {
			var filtered []string
			for _, id := range scope {
				if slices.Contains(pr.ShowDates, b.eventsByID[id].StartDate) {
					filtered = append(filtered, id)
				}
			}
			if len(filtered) > 0 {
				scope = filtered
			}
		}
		r := b.mergeRound(a, when, pr, res.Tour, artistIDs, annNotes, scope)
		if len(a.Edits) > 0 {
			r.Changes = append(r.Changes, b.edits(a, ticketKey(pr))...)
		}
		if b.sameStopSale(r, pr, scope) && len(scope) > len(r.EventIDs) {
			continue
		}
		for _, id := range scope {
			r.EventIDs = appendUnique(r.EventIDs, id)
		}
	}
}
