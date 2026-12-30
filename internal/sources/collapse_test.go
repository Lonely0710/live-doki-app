package sources

import (
	"fmt"
	"strings"
	"testing"
)

func TestSeriesKeyStripsPrefectureSuffix(t *testing.T) {
	a := seriesKey(`「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」兵庫公演`)
	b := seriesKey(`「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」北海道公演`)
	c := seriesKey(`「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」東京都公演`)
	if a == "" || a != b || b != c {
		t.Fatalf("series keys should match: %q / %q / %q", a, b, c)
	}
}

func TestLinksWithTitleExtractsCalendarCellDate(t *testing.T) {
	var cells strings.Builder
	cells.WriteString(`<p class="month">2026.12</p>`)
	for day := 1; day <= 8; day++ {
		if day == 2 {
			cells.WriteString(`<div class="cell"><span class="date font-en">2</span><a href="/schedule/detail/22942"><p class="tit">「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」兵庫公演</p></a></div>`)
			continue
		}
		fmt.Fprintf(&cells, `<div class="cell"><span class="date font-en">%d</span></div>`, day)
	}
	links := linksWithTitle(cells.String(), "https://mrsgreenapple.com/schedule/list/", `<p class="tit">`)
	if len(links) != 1 {
		t.Fatalf("links = %d, want 1", len(links))
	}
	if links[0].Date != "2026-12-02" {
		t.Fatalf("link Date = %q, want 2026-12-02", links[0].Date)
	}
	if links[0].Series == "" {
		t.Fatal("link Series should be populated")
	}
}
