package dedup

import (
	"strings"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

// Only exact aliases refer to the same building. "Tokyo Dome City Hall"
// must never match the stadium by virtue of a shared prefix.
func venueKey(v string) string {
	k := normalize.Key(v)
	switch k {
	case "渋谷wwwx": // i18n:ignore Japanese source text
		return "wwwx"
	case "台北流行音楽中心": // i18n:ignore Japanese venue name
		return "taipeimusiccenterperformancehall"
	case "tokyodome":
		return "東京ドーム" // i18n:ignore Japanese source text
	case "kyoceradomeosaka":
		return "京セラドーム大阪" // i18n:ignore Japanese source text
	}
	return k
}

func venueMatch(a, b string) bool {
	ka, kb := venueKey(a), venueKey(b)
	if ka == "" || kb == "" {
		return false
	}
	if ka == kb {
		return true
	}
	// A fully spelled-out hall in parentheses, or a bilingual venue.
	return qualifiedVenue(a, kb) || qualifiedVenue(b, ka)
}

func qualifiedVenue(full, key string) bool {
	if len([]rune(key)) < 4 {
		return false
	}
	s := normalize.Text(full)
	if left, _, ok := strings.Cut(s, " - "); ok && venueKey(left) == key && len([]rune(key)) >= 10 {
		return true
	}
	for _, pair := range [][2]string{{"(", ")"}, {"〈", "〉"}} {
		left, tail, ok := strings.Cut(s, pair[0])
		if !ok {
			continue
		}
		inner, rest, ok := strings.Cut(tail, pair[1])
		if !ok || strings.TrimSpace(rest) != "" {
			continue
		}
		if venueKey(strings.TrimPrefix(strings.TrimSpace(inner), "旧")) == key || venueKey(left) == key { // i18n:ignore Japanese source text
			return true
		}
	}
	return false
}

func tourMatch(a, b string) bool {
	ka, kb := normalize.Key(a), normalize.Key(b)
	if ka == "" || kb == "" {
		return false
	}
	if ka == kb {
		return true
	}
	short, long := ka, kb
	if len([]rune(kb)) < len([]rune(ka)) {
		short, long = kb, ka
	}
	return len([]rune(short)) >= 10 && strings.Contains(long, short)
}

func overlap(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

// linkRounds connects rounds announced without shows to the shows of the
// same artist and tour, and propagates missing TicketURL via eventsByID.
func (b *builder) linkRounds(anns []domain.PublicAnnouncement) {
	byID := make(map[string]domain.PublicAnnouncement, len(anns))
	for _, a := range anns {
		byID[a.ID] = a
	}
	for _, r := range b.rounds {
		if len(r.EventIDs) == 0 {
			for _, e := range b.events {
				if overlap(e.ArtistIDs, r.ArtistIDs) && tourMatch(e.Tour, r.Tour) {
					r.EventIDs = append(r.EventIDs, e.ID)
				}
			}
		}
		// A ticket-only notice can identify a single upcoming show by
		// explicitly linking the schedule even when its headlines differ.
		if len(r.EventIDs) == 0 && r.OpensAt != nil {
			var candidates []string
			for _, e := range b.events {
				if !overlap(e.ArtistIDs, r.ArtistIDs) || e.StartDate.Before(r.OpensAt.Date) {
					continue
				}
				if linksSchedule(byID, r.AnnouncementIDs, e.AnnouncementIDs) {
					candidates = append(candidates, e.ID)
				}
			}
			if len(candidates) == 1 {
				r.EventIDs = candidates
			}
		}
		if r.OpensAt != nil && len(r.EventIDs) > 1 {
			var eligible []string
			for _, id := range r.EventIDs {
				if !b.eventsByID[id].StartDate.Before(r.OpensAt.Date) {
					eligible = append(eligible, id)
				}
			}
			if len(eligible) > 0 {
				r.EventIDs = eligible
			}
		}
		if len(r.EventIDs) == 0 {
			if note := b.msgs().NoteUnlinkedRound(); !contains(r.ReviewNotes, note) {
				r.ReviewNotes = append(r.ReviewNotes, note)
			}
			r.NeedsReview = true
		}
		if r.PurchaseURL != "" {
			for _, id := range r.EventIDs {
				if e := b.eventsByID[id]; e != nil && e.TicketURL == "" {
					e.TicketURL = r.PurchaseURL
				}
			}
		}
	}
}

func removeNote(e *domain.PublicEvent, n string) {
	var keep []string
	for _, x := range e.ReviewNotes {
		if x != n {
			keep = append(keep, x)
		}
	}
	e.ReviewNotes = keep
	e.NeedsReview = len(keep) > 0
}

func addNote(e *domain.PublicEvent, n string) {
	if n == "" || contains(e.ReviewNotes, n) {
		return
	}
	e.ReviewNotes = append(e.ReviewNotes, n)
	e.NeedsReview = true
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func appendUnique(xs []string, ys ...string) []string {
	for _, y := range ys {
		if y != "" && !contains(xs, y) {
			xs = append(xs, y)
		}
	}
	return xs
}

// Limit an explicitly named stop to matching shows. Keep the full list
// for exclusions and multi-stop sales rather than guessing their scope.
func (b *builder) roundScope(name string, ids []string) []string {
	if !strings.Contains(name, "公演") || strings.Contains(name, "以外") || strings.Count(name, "公演") != 1 { // i18n:ignore Japanese source text
		return ids
	}
	var matched []string
	for _, id := range ids {
		e := b.eventsByID[id]
		if e.Prefecture != "" && strings.Contains(name, e.Prefecture+"公演") || strings.HasPrefix(e.VenueName, "横浜") && strings.Contains(name, "横浜公演") { // i18n:ignore Japanese source text
			matched = append(matched, id)
		}
	}
	if len(matched) > 0 {
		return matched
	}
	return ids
}

func linksSchedule(anns map[string]domain.PublicAnnouncement, notices, shows []string) bool {
	for _, n := range notices {
		for _, s := range shows {
			page := anns[s]
			if page.URL == "" || page.Anchor != "" || n == s {
				continue
			}
			for _, token := range strings.Fields(anns[n].RawText) {
				if token == page.URL {
					return true
				}
			}
		}
	}
	return false
}
