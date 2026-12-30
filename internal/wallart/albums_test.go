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

type albumPages map[string]string

func (p albumPages) Get(_ context.Context, raw string) (*sources.Response, error) {
	body, ok := p[raw]
	if !ok {
		return nil, fmt.Errorf("unavailable catalogue %s", raw)
	}
	return &sources.Response{URL: raw, Body: []byte(body)}, nil
}

func TestAlbumArtistBinding(t *testing.T) {
	// No HTTP request, including to a similarly named artist or a shared
	// label site with a different artist path.
	for _, ar := range []domain.Artist{
		{Name: "Other", OfficialURL: "https://vaundy.jp/"},
		{Name: "Vaundy", OfficialURL: "https://vaundy.jp.example/"},
		{Name: "なとり", OfficialURL: "https://www.sonymusic.co.jp/artist/natori2/"},
		{Name: "Aimer", OfficialURL: "https://user@aimer-web.jp/"},
	} {
		got, err := AlbumCandidates(t.Context(), nil, ar)
		if err != nil || len(got) != 0 {
			t.Errorf("unexpected catalogue for %+v: %v, %v", ar, got, err)
		}
	}
}

func TestAlbumSonyCatalogue(t *testing.T) {
	const page = "https://www.sonymusic.co.jp/json/v2/artist/aimer/discography/start/0/count/100"
	const cdn = "www.sonymusic.co.jp/adm_image/common/artist_image/70006000/70006593/jacket_image/"
	// Reduced Sony JSONP. Keep the ordinary sleeve even when a deluxe
	// edition comes first, and leave other artists and videos out.
	album := `{"artistFolder":"aimer","artistName":"Aimer","title":"Open α Door","type":"アルバム","representative_goods_number":"VVCL-2310","image_original":"http://` + cdn + `336452.jpg"}`
	variant := func(title, format, file string) string {
		return strings.NewReplacer("Open α Door", title, "アルバム", format, "336452", file).Replace(album)
	}
	body := "callback({\"items\":[" + strings.Join([]string{
		variant("Live to Survive", "配信限定", "1"),
		variant("Deep down", "ミニアルバム", "2"),
		variant("Open α Door【初回生産限定盤】", "アルバム", "3"),
		variant("Live at Budokan", "BD", "4"),
		strings.Replace(variant("Another", "アルバム", "5"), "Aimer", "Aimer Duo", 1),
		strings.Replace(variant("Other", "アルバム", "6"), "aimer", "other", 1),
		strings.Replace(variant("Invalid", "アルバム", "7"), cdn, "localhost/", 1),
		album, album,
	}, ",") + "]});"
	ar := domain.Artist{Name: "エメ", Aliases: []string{"Ａｉｍｅｒ"}, OfficialURL: "https://www.aimer-web.jp/"}
	got, err := AlbumCandidates(t.Context(), albumPages{page: body}, ar)
	want := []string{"Open α Door", "Deep down", "Live to Survive"}
	if err != nil || len(got) != len(want) {
		t.Fatalf("catalogue: %+v, %v", got, err)
	}
	for i, c := range got {
		if c.Title != want[i] || c.Page != "https://www.sonymusic.co.jp/artist/aimer/discography/VVCL-2310" {
			t.Errorf("unexpected release %+v", c)
		}
	}
	if got[0].URL != "https://"+cdn+"336452.jpg" {
		t.Errorf("ordinary edition: %+v", got[0])
	}
	if _, err := AlbumCandidates(t.Context(), albumPages{page: "callback("}, ar); err == nil {
		t.Error("expected malformed feed error")
	}
}

func TestAlbumOfficialArtwork(t *testing.T) {
	const cdn = "https://s3-aop.plusmember.jp/prod/public/officialhigedandism/contents/discography/"
	const page = "https://higedan.com/discography/"
	p := albumPages{page: `<li class="single"><img style="background-image:url(` + cdn + `a.jpeg)" alt="Universe"></li>
		<li class="dvd"><img style="background-image:url(` + cdn + `b.jpeg)" alt="Arena Tour"></li>
		<li class="album"><img src="/dummy.gif" style="background-image:url('` + cdn + `c.jpeg');" alt="<span>Major 2nd Album</span>Editorial">
		<span class="blur"><img src="` + cdn + `c.jpeg" alt="Editorial"></span></li>
		<img src="https://invalid.example/contents/discography/d.jpeg" alt="banner">`}
	got, err := AlbumCandidates(t.Context(), p, domain.Artist{Name: "Official髭男dism", OfficialURL: "https://higedan.com/"})
	want := []Candidate{{URL: cdn + "c.jpeg", Title: "Editorial", Page: page}, {URL: cdn + "a.jpeg", Title: "Universe", Page: page}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestAlbumOfficialCatalogues(t *testing.T) {
	// Minimal snippets from the public artist and label listings.
	for _, tc := range []struct{ host, body, title, fragment string }{
		{"radwimps.jp", `<a href="/music/16106/"><div><img src="/wp-content/uploads/a.jpg"></div><p class="title">あにゅー</p></a>`, "あにゅー", "/wp-content/uploads/a.jpg"},
		{"fujiikaze.com", `<a href="/music/prema/"><img src="/wp-content/uploads/p.jpg"><span class="fk-music-archive__text">Prema<span class="--category">ALBUM</span></span></a>`, "Prema", "/wp-content/uploads/p.jpg"},
		{"hoshinogen.com", `<img src="../image.php?wiid=105" alt="Gen">`, "Gen", "hoshinogen.com/image.php?wiid=105"},
		{"ado-dokidokihimitsukichi-daigakuimo.com", `<a href="/ado/products/0/"><img src="https://content-jp.umgi.net/products/bad.jpg"></a>
			<div class="article--product"><a href="/ado/products/tyct-60273/"><img src="https://content-jp.umgi.net/products/ty/cover.jpg"></a>
			<p class="prod-name"><a href="/ado/products/tyct-60273/">残夢 [通常盤]</a></p></div>`, "残夢", "/products/ty/cover.jpg"},
		{"zutomayo.net", `<div class="ztmy-disco-inner"><h3 class="ztmy-disco-ttl">4th FULL ALBUM<br>『形藻土』(KEISOUDO)</h3>
			<a href="/release/36/"><img src="/share/release/36/keisoudo_jk.jpg"></a></div>`, "形藻土", "/36/keisoudo_jk.jpg"},
		{"atarayo-jp.com", `<a href="/musics/21060"><img alt="私雨に夏の灯を知る" src="/cover.jpg"></a>`, "私雨に夏の灯を知る", "/cover.jpg"},
		{"yuika-official.jp", `<img src="/img/22/YI_DISCOGRAPHY_2136_1_png.png">`, "", "/img/22/YI_DISCOGRAPHY_2136_1_png.png"},
		{"kinggnu.jp", `<a href="ceremony-king-gnu-3rd-album/"><img src="img/ceremony.jpg" alt="CEREMONY"></a>`, "CEREMONY", "/music/img/ceremony.jpg"},
		{"373official.com", `<a href="/pages/937734/discography/stillawake"><noscript><img src="https://assets.studio-site.com/path/cover_small.webp" alt="Kissing the machine"></noscript></a>`, "Kissing the machine", "/path/cover_small.webp"},
		{"reissuerecords.net", `<article><a href="/discography/lost-corner/"><img src="/rr/wp-content/uploads/lc.jpg"></a><h1>LOST CORNER</h1></article>`, "LOST CORNER", "/uploads/lc.jpg"},
	} {
		t.Run(tc.host, func(t *testing.T) {
			cat := discographies[tc.host]
			page := cat.pages[0]
			got, err := AlbumCandidates(t.Context(), albumPages{page: tc.body}, domain.Artist{Name: cat.artist, OfficialURL: "https://" + tc.host + "/"})
			if err != nil || len(got) != 1 || got[0].Title != tc.title || !strings.HasSuffix(got[0].URL, tc.fragment) || got[0].Page != page {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestAlbumYOASOBISquareCoversAndPartialFailure(t *testing.T) {
	pages := discographies["yoasobi-music.jp"].pages
	p := albumPages{
		pages[0]: `<meta property="og:title" content="6/26発売「THE BOOK for,」"><meta property="og:description" content="Listen to content by YOASOBI.">
			<img class="cover__artwork-img" src="https://linkstorage.linkfire.com/medialinks/images/id/artwork-440x440.jpg">`,
		pages[1]: `<meta property="og:title" content="YOASOBI - 夜に駆ける"><meta property="og:image" content="https://i.ffmcdn.com/wide-banner.jpg">
			<div class="song-player-bg player-content dimmed audio" style="background-image:url(https://imagestore.ffm.to/link/night.jpg);"></div>`,
		pages[2]: `<meta property="og:title" content="Other - 群青"><div class="song-player-bg audio" style="background-image:url(https://imagestore.ffm.to/link/other.jpg)"></div>`,
	}
	ar := domain.Artist{Name: "YOASOBI", OfficialURL: "https://www.yoasobi-music.jp/"}
	got, err := AlbumCandidates(t.Context(), p, ar)
	if err != nil || len(got) != 2 || got[0].Title != "THE BOOK for," || got[1].Title != "夜に駆ける" || got[1].URL != "https://imagestore.ffm.to/link/night.jpg" {
		t.Fatalf("got %+v, %v", got, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := AlbumCandidates(ctx, nil, ar); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}
