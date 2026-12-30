package bulletin

import (
	"net/url"
	"regexp"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/parser"
	"livedoki/internal/sources"
)

var liveFeed = regexp.MustCompile(`^(/json/v2/artist/[A-Za-z0-9_-]+)/live/start/[0-9]+/count/[0-9]+/?$`)

// The latest NEWS window can be shorter than a tour. Check the wider
// public feed once per artist for explicitly cancelled, unplaced stops.
func (r reader) cancellations(src domain.SourceConfig, pending []task) (Result, error) {
	var out Result
	u, err := url.Parse(src.URL)
	if err != nil || !sources.IsSonyFeed(src) || !liveFeed.MatchString(u.Path) {
		return out, nil
	}
	u.Path = liveFeed.ReplaceAllString(u.Path, "$1/information/start/0/count/100")
	u.RawQuery = ""
	news := domain.SourceConfig{ID: src.ID, Kind: src.Kind, Artist: src.Artist, URL: u.String(), Layer: domain.LayerNews, Article: domain.ArticleOptions{Keywords: []string{"中止"}}} // i18n:ignore notice type
	res, err := (sources.API{}).Fetch(r.ctx, news, sources.Env{Get: r.get, Now: func() time.Time { return r.now }})
	if err != nil {
		return out, err
	}
	out.Warnings = res.Warnings
	for _, t := range pending {
		for _, a := range res.Announcements {
			if line := parser.CancellationLine(t.e, a.Title, a.RawText); line != "" {
				out.Checks = append(out.Checks, Check{t.a, domain.ScheduleCheck{
					Date: t.e.Date, URL: a.URL, Text: a.Title + "\n" + line, FetchedAt: r.now, CancelledAt: a.PublishedAt,
				}})
				break
			}
		}
	}
	return out, nil
}
