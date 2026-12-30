package wallart

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

type posterPages struct {
	pages map[string]string
	calls []string
}

func (p *posterPages) Get(_ context.Context, raw string) (*sources.Response, error) {
	p.calls = append(p.calls, raw)
	body, ok := p.pages[raw]
	if !ok {
		return nil, fmt.Errorf("unexpected poster page %q", raw)
	}
	return &sources.Response{URL: raw, Status: 200, Text: body}, nil
}

func TestPosterOfficialListings(t *testing.T) {
	const listing = "https://reissuerecords.net/live/"
	const tour = "https://fujiikaze.com/tour/"
	const live = "https://zutomayo.net/live/"
	// Reduced from the official listings. The same poster can appear once
	// per date and have a different cache-busting query on a later row.
	p := &posterPages{pages: map[string]string{
		listing: `<title>LIVE</title><a href="/2026/10/22/kenshi-yonezu-2026-2027-world-tour-ghost/">
			<div class="cover" data-src="https://s3-reissue.s3.ap-northeast-1.amazonaws.com/rr/wp-content/uploads/ghost_add1-600x750.jpg"></div>
			<h1>KENSHI YONEZU 2026-2027 WORLD TOUR / GHOST</h1></a>`,
		tour: `<title>Tour | Fujii Kaze OFFICIAL SITE</title>
			<a href="/tour/fujii-kaze-north-america-tour-2025/"><img src="../NATourKV2025_250801.png?v=1"></a>
			<img src="/NATourKV2025_250801.png?v=2">
			<img src="/tour_banner_pc_2608-compressed.jpg" alt="バナー">
			<a href="/music/live-album"><img src="/tour-2025.jpg"></a>`,
		live: `<title>LIVE一覧 | ZUTOMAYO</title><section class="ztmy-live-list">
			<div class="ztmy-live-image-list"><img src="//cdn.example.com/share/live/2027/apicula-denki_kv.jpg" alt=""></div>
			<img src="/share/cosmic/cosmic_kv.jpg"></section>`,
	}}
	got, err := PosterCandidates(t.Context(), p, domain.Artist{}, []string{listing, tour, live})
	want := []string{
		"https://s3-reissue.s3.ap-northeast-1.amazonaws.com/rr/wp-content/uploads/ghost_add1-600x750.jpg",
		"https://fujiikaze.com/NATourKV2025_250801.png?v=1",
		"https://cdn.example.com/share/live/2027/apicula-denki_kv.jpg",
		"https://zutomayo.net/share/cosmic/cosmic_kv.jpg",
	}
	if err != nil || len(got) != len(want) {
		t.Fatalf("got %v, err %v", got, err)
	}
	for i, c := range got {
		if c.URL != want[i] || c.Page != []string{listing, tour, live, live}[i] {
			t.Errorf("wrong poster or source: %+v", c)
		}
	}
}

func TestPosterLimitsAndExclusions(t *testing.T) {
	const home = "https://artist.example/"
	const detail = home + "schedule/detail/22942"
	p := &posterPages{pages: map[string]string{
		home: `<meta property="og:image" content="/tour-share.jpg">
			<img src="/img/profile.jpg"><img src="/tour-logo.jpg"><img src="/tour-avatar.jpg">
			<img src="/tour-dvd.jpg"><img src="/tour-banner.jpg">
			<a href="https://unrelated.example/tour/">TOUR</a>
			<a href="/fc/tour/">TOUR</a><a href="/schedule/detail/22942">LIVE Ringo Jam Tour</a>`,
		detail: `<title>Ringo Jam Tour “SHADOWS” -Mrs. GREEN APPLE OFFICIAL SITE｜OFFICIAL FAN CLUB</title>
			<meta property="og:image" content="https://mrsgreenapple.com/og_image_2026.png">
			<a href="/live/other">TOUR</a>
			<img src="https://aop-emtg-jp.s3.amazonaws.com/prod/public/mga/contents/information/f5fba6bb04604bae6c08ff0cb6bbb23d.JPG">
			<img src="https://aop-emtg-jp.s3.amazonaws.com/prod/public/mga/contents/information/f5fba6bb04604bae6c08ff0cb6bbb23d.JPG">
			<img src="/tour/Seat_Map.png"><img src="/tour/goods.gif">
			<img src="http://127.0.0.1/live.jpg"><img src="https://user:pass@example.com/tour.png">`,
	}}
	pages := []string{"https://ticket.pia.jp/live/", "https://eplus.jp/tour", "https://l-tike.com/tour",
		"https://fc.artist.example/tour", home + "login", home + "members/live", home + "ticket/detail/?id=95",
		"https://member.vaundy.jp/feature/ARENATOUR_2728", home + "feature/oneroomparty_2027"}
	got, err := PosterCandidates(t.Context(), p, domain.Artist{OfficialURL: home}, pages)
	if err != nil || len(got) != 1 || got[0].Page != detail || !strings.HasSuffix(got[0].URL, ".JPG") {
		t.Fatalf("unexpected posters %+v, err %v", got, err)
	}
	if !slices.Equal(p.calls, []string{home, detail}) {
		t.Fatalf("unexpected requests %v", p.calls)
	}
}

func TestPosterPublicEventArtworkIDs(t *testing.T) {
	const site = "https://www.hoshinogen.com"
	const one = site + "/ticket/detail/?id=90"
	const two = site + "/ticket/detail/?id=86"
	p := &posterPages{pages: map[string]string{
		one: `<title>星野源のオールナイトニッポン in 日本武道館</title>
			<meta property="og:image" content="/image.php?tiid=105">
			<meta name="twitter:image" content="/image.php?tiid=105">`,
		two: `<title>Gen Hoshino Live in Korea</title>
			<meta property="og:image" content="/image.php?tiid=95">
			<meta name="twitter:image" content="/image.php?wiid=95">`,
	}}
	got, err := PosterCandidates(t.Context(), p, domain.Artist{}, []string{one, two})
	if err != nil || len(got) != 2 || got[0].URL != site+"/image.php?tiid=105" || got[1].URL != site+"/image.php?tiid=95" {
		t.Fatalf("unexpected event artwork %+v, err %v", got, err)
	}
}

func TestPosterPrioritizesVisualAnnouncementsWithinPageLimit(t *testing.T) {
	const home = "https://artist.example/"
	p := &posterPages{pages: map[string]string{
		home: `<a href="/news/first">FESTIVAL</a><a href="/news/second">LIVE</a>
			<a href="/news/third">LIVE</a><a href="/news/fourth">LIVE</a><a href="/news/fifth">LIVE</a>
			<a href="/news/detail/11145">Vaundy JAPAN ARENA TOUR 2027-2028 開催決定！</a>`,
		home + "news/detail/11145": `<title>Vaundy JAPAN ARENA TOUR 2027-2028</title>
			<img src="/contents/information/8b85923527be9b1dc0ea83897ede2f03.jpeg">`,
	}}
	got, err := PosterCandidates(t.Context(), p, domain.Artist{OfficialURL: home}, nil)
	if err != nil || len(got) != 1 || len(p.calls) != 5 || p.calls[1] != home+"news/detail/11145" {
		t.Fatalf("unexpected candidates %+v, requests %v, err %v", got, p.calls, err)
	}
}

func TestSonyPosterSourceAndTourVariety(t *testing.T) {
	const feed = "https://www.sonymusic.co.jp/json/v2/artist/YOASOBI/live/start/0/count/50"
	p := &posterPages{pages: map[string]string{
		feed: `callback({"items":[
			{"tourName":"FESTIVAL YOASOBI出演決定！","tourImage":"/adm_image/common/artist_image/90000/90055/live_image/69168.jpg","link":"/PR/YOASOBI/live/1"},
			{"tourName":"【韓国】YOASOBI 11-CITY ASIA-OCEANIA TOUR IN GOYANG","tourImage":"/adm_image/common/artist_image/90000/90055/live_image/72027.jpg","link":"/PR/YOASOBI/live/55965"},
			{"tourName":"【シドニー】YOASOBI 11-CITY ASIA-OCEANIA TOUR IN Sydney","tourImage":"/adm_image/common/artist_image/90000/90055/live_image/71959.jpg","link":"/PR/YOASOBI/live/55950"},
			{"tourName":"YOASOBI HALL TOUR 2025","tourInfo":"<img src=\"/img/common/artist_image/90000/90055/images/hall.jpg\">","link":"/PR/YOASOBI/live/2"},
			{"tourName":"TOUR","tourImage":"/img/common/artist_image/90000/90055/images/seatmap.png","link":"/PR/YOASOBI/live/3"}
		]});`,
	}}
	got, err := PosterCandidates(t.Context(), p, domain.Artist{Name: "YOASOBI"}, []string{feed})
	if err != nil || len(got) != 2 || got[0].Page != "https://www.sonymusic.co.jp/PR/YOASOBI/live/55965" || !strings.HasSuffix(got[1].URL, "/hall.jpg") {
		t.Fatalf("unexpected candidates %+v, err %v", got, err)
	}
}

func TestPosterCancelAndFailures(t *testing.T) {
	p := &posterPages{}
	ar := domain.Artist{OfficialURL: "https://artist.example/"}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := PosterCandidates(ctx, p, ar, nil); !errors.Is(err, context.Canceled) || len(p.calls) != 0 {
		t.Fatal("cancelled before request", err, p.calls)
	}
	if _, err := PosterCandidates(t.Context(), p, ar, nil); err == nil || !strings.Contains(err.Error(), ar.OfficialURL) {
		t.Fatal("missing source context", err)
	}
}
