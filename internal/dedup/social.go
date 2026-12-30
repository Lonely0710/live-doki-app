package dedup

import (
	"strings"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

// Attach a post once after parsing. Reposts, search hits and quoted posts
// cannot introduce another event, round or calendar entry. Keep the public
// address and matched billing, not a copy of the surrounding discussion.
func (b *builder) linkPosts(anns []domain.PublicAnnouncement) []domain.PublicAnnouncement {
	byPost := map[string]string{}
	for _, a := range anns {
		if strings.HasPrefix(a.URL, "https://x.com/") {
			byPost[normalize.URL(a.URL)] = a.ID
		}
	}
	var refs []domain.PublicAnnouncement
	for _, a := range anns {
		link := a.Social
		if link == nil || link.Post == "" || link.CheckedAt.IsZero() {
			continue
		}
		key := normalize.URL(link.Post)
		for _, e := range b.events {
			if !contains(e.AnnouncementIDs, a.ID) {
				continue
			}
			id := byPost[key]
			if id == "" {
				id = normalize.ID("n-", key)
				byPost[key] = id
				text := link.Query
				if link.Target != "" {
					text += "\n" + link.Target
				}
				refs = append(refs, domain.PublicAnnouncement{ID: id, SourceID: a.SourceID, URL: link.Post,
					Title: link.Query, RawText: text, PublishedAt: link.PublishedAt, FetchedAt: link.CheckedAt, ArtistHints: a.ArtistHints})
			}
			e.AnnouncementIDs = appendUnique(e.AnnouncementIDs, id)
		}
	}
	return refs
}

// Drop weak extraction warnings only when a structured listing independently
// confirms the artist, day, venue and any displayed start time. Keep all conflicting evidence,
// ambiguous double bills and any other review reasons.
func (b *builder) trimResolvedNotes() {
	for e, slot := range b.confirmedSlots {
		if len(e.ReviewNotes) == 0 || (e.StartAt == nil) != (slot == nil) || slot != nil && *e.StartAt != *slot || e.VenueName == "" {
			continue
		}
		unique := true
		for _, other := range b.eventsByDate[e.StartDate] {
			if e != other && overlap(e.ArtistIDs, other.ArtistIDs) {
				unique = false
				break
			}
		}
		if unique {
			removeNote(e, b.msgs().NoteVenueIncomplete())
			removeNote(e, b.msgs().NoteProseDates())
		}
	}
}
