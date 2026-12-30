package brand

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

func TestExtractOfficialAssets(t *testing.T) {
	cases := []struct {
		name      string
		url       string
		html      string
		wantLogo  string
		wantAlt   string
		wantIcon  string
		wantHero  string
		wantColor bool
	}{
		{
			name: "higedan svg skips fanclub",
			url:  "https://higedan.com/",
			html: `
				<meta property="og:image" content="/og_img_of.png">
				<meta name="theme-color" content="#333">
				<link rel="icon" href="/favicon.ico">
				<link rel="apple-touch-icon" href="/apple-touch-icon_of.png">
				<img src="/static/officialhigedandism/official/common/logo--fc.svg" alt="fc">
				<img src="/static/officialhigedandism/official/common/logo.svg" alt="Official髭男dism">
			`,
			wantLogo:  "https://higedan.com/static/officialhigedandism/official/common/logo.svg",
			wantIcon:  "https://higedan.com/apple-touch-icon_of.png",
			wantHero:  "https://higedan.com/og_img_of.png",
			wantColor: false,
		},
		{
			name: "radwimps dark and white svg pair",
			url:  "https://radwimps.jp/",
			html: `
				<meta property="og:image" content="/assets/images/common/ogp.jpg">
				<meta name="theme-color" content="#D7261E">
				<link rel="apple-touch-icon" sizes="180x180" href="/apple-touch-icon.png">
				<img src="/assets/images/common/logo.svg" alt="RADWIMPS">
				<img src="/assets/images/common/logo_white.svg" alt="RADWIMPS">
			`,
			wantLogo:  "https://radwimps.jp/assets/images/common/logo.svg",
			wantAlt:   "https://radwimps.jp/assets/images/common/logo_white.svg",
			wantIcon:  "https://radwimps.jp/apple-touch-icon.png",
			wantHero:  "https://radwimps.jp/assets/images/common/ogp.jpg",
			wantColor: true,
		},
		{
			name: "zutomayo black and white svg pair",
			url:  "https://zutomayo.net/",
			html: `
				<img src="/themes/zutomayo/_assets/img/logo_zutomayo_b_jp.svg" alt="ZUTOMAYO">
				<img src="/themes/zutomayo/_assets/img/logo_zutomayo_w_jp.svg" alt="ZUTOMAYO">
			`,
			wantLogo: "https://zutomayo.net/themes/zutomayo/_assets/img/logo_zutomayo_b_jp.svg",
			wantAlt:  "https://zutomayo.net/themes/zutomayo/_assets/img/logo_zutomayo_w_jp.svg",
		},
		{
			name: "skips generic sony icon and umj fb ogp",
			url:  "https://www.sonymusic.co.jp/artist/natori/",
			html: `
				<meta property="og:image" content="https://www.universal-music.co.jp/wp-content/themes/umj-parent/img/fb_um_logo_m.jpg">
				<link rel="apple-touch-icon" href="https://www.sonymusic.co.jp/common/assets/images/favicon/apple-icon-180x180.png">
				<img src="https://www.hoshinogen.com/assets/images/common/yellow-magazine-plus-primary-logo-black.svg">
			`,
			wantLogo: "",
			wantIcon: "",
			wantHero: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Extract(tc.url, []byte(tc.html))
			if got.LogoURL != tc.wantLogo {
				t.Errorf("LogoURL = %q, want %q", got.LogoURL, tc.wantLogo)
			}
			if got.LogoAltURL != tc.wantAlt {
				t.Errorf("LogoAltURL = %q, want %q", got.LogoAltURL, tc.wantAlt)
			}
			if got.IconURL != tc.wantIcon {
				t.Errorf("IconURL = %q, want %q", got.IconURL, tc.wantIcon)
			}
			if got.HeroURL != tc.wantHero {
				t.Errorf("HeroURL = %q, want %q", got.HeroURL, tc.wantHero)
			}
			if got.HasThemeColor != tc.wantColor {
				t.Errorf("HasThemeColor = %v, want %v", got.HasThemeColor, tc.wantColor)
			}
		})
	}
}

func TestRasterLogoAndSVGColorHelpers(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	for y := 2; y < 8; y++ {
		for x := 2; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 20, G: 20, B: 20, A: 200})
		}
	}
	light, mono := AnalyzeRasterLogo(img)
	if light || !mono {
		t.Fatalf("dark mono logo: light=%v mono=%v, want false,true", light, mono)
	}
	inv := InvertMonochrome(img)
	r, g, b, a := inv.At(4, 4).RGBA()
	if r != 0xc8c8 || g != 0xc8c8 || b != 0xc8c8 || a != 0xc8c8 {
		t.Fatalf("inverted pixel unexpected: %x %x %x %x", r, g, b, a)
	}
	if !SVGIsMonochrome([]byte(`<svg><path fill="#111111"/><path stroke="rgb(240,240,240)"/></svg>`)) {
		t.Fatal("expected monochrome SVG")
	}
	if SVGIsMonochrome([]byte(`<svg><path fill="#D4A21E"/></svg>`)) {
		t.Fatal("expected non-monochrome SVG")
	}
}

func TestIsUsableHero(t *testing.T) {
	white := image.NewRGBA(image.Rect(0, 0, 600, 320))
	for y := 0; y < 320; y++ {
		for x := 0; x < 600; x++ {
			white.Set(x, y, color.White)
		}
	}
	if IsUsableHero(white) {
		t.Fatal("solid white hero should be rejected")
	}
	dark := image.NewRGBA(image.Rect(0, 0, 600, 320))
	for y := 0; y < 320; y++ {
		for x := 0; x < 600; x++ {
			dark.Set(x, y, color.RGBA{R: 20, G: 40, B: 90, A: 255})
		}
	}
	if !IsUsableHero(dark) {
		t.Fatal("valid dark hero should be accepted")
	}
}

type testGetter struct{ client *http.Client }

func (g testGetter) Get(ctx context.Context, rawURL string) (*sources.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, staticErr("http error")
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return &sources.Response{URL: rawURL, Status: resp.StatusCode, Body: buf.Bytes()}, nil
}

func TestStoreClearDropsArtistAndTourAssets(t *testing.T) {
	s := NewStore()
	s.Restore(map[string]Asset{
		"a-1":      {ArtistID: "a-1", LogoSVG: []byte("<svg/>")},
		"tour:one": {ArtistID: "tour:one", HeroImage: image.NewRGBA(image.Rect(0, 0, 8, 8))},
	})
	version := s.Version()
	changes := 0
	s.OnChange = func(string) { changes++ }
	s.OnProgress = func() { t.Error("Clear unexpectedly reported fetch progress") }
	s.Clear()
	if _, ok := s.Get("a-1"); ok || len(s.Snapshot()) != 0 {
		t.Fatal("Clear retained cached brand assets")
	}
	if s.Version() != version+1 || changes != 0 {
		t.Fatalf("Clear changed version %d to %d and fired %d callbacks", version, s.Version(), changes)
	}
	s.put(Asset{ArtistID: "a-1", LogoSVG: []byte("<svg/>")})
	if got, ok := s.Get("a-1"); !ok || !got.HasLogo() || changes != 1 {
		t.Fatal("store or change callback stopped working after Clear")
	}
}

func TestStoreFetchAndTTL(t *testing.T) {
	var iconBuf bytes.Buffer
	ic := image.NewRGBA(image.Rect(0, 0, 32, 32))
	_ = png.Encode(&iconBuf, ic)
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			hits++
			_, _ = w.Write([]byte(`<img src="/logo.svg"><link rel="apple-touch-icon" href="/icon.png"><meta property="og:image" content="/missing.jpg">`))
		case "/logo.svg":
			_, _ = w.Write([]byte(`<svg viewBox="0 0 100 20"><path fill="#000" d="M0 0h100v20H0z"/></svg>`))
		case "/icon.png":
			_, _ = w.Write(iconBuf.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	st := NewStore()
	st.Now = func() time.Time { return now }
	ar := domain.Artist{ID: "a-test", Name: "Test", OfficialURL: srv.URL + "/"}
	g := testGetter{client: srv.Client()}

	if !st.Fetch(context.Background(), g, []domain.Artist{ar}, false) {
		t.Fatal("expected Fetch to run")
	}
	got, ok := st.Get("a-test")
	if !ok || len(got.LogoSVG) == 0 || got.IconImage == nil {
		t.Fatalf("unexpected asset: ok=%v logo=%d icon=%v", ok, len(got.LogoSVG), got.IconImage != nil)
	}
	// Within TTL: must skip without re-fetching.
	st.Fetch(context.Background(), g, []domain.Artist{ar}, false)
	if hits != 1 {
		t.Fatalf("hits = %d, want 1 within TTL", hits)
	}
	// Export helper check for unused os/filepath/strings warnings avoided below.
	if outDir := os.Getenv("TEST_BRAND_OUT"); outDir != "" {
		_ = os.WriteFile(filepath.Join(outDir, "check.txt"), []byte(strings.TrimSpace("ok")), 0o644)
	}
}

func makePNGInICO(t *testing.T, img image.Image) []byte {
	t.Helper()
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // type: icon
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // count
	buf.WriteByte(byte(b.Dx()))
	buf.WriteByte(byte(b.Dy()))
	buf.WriteByte(0)
	buf.WriteByte(0)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(pngBuf.Len()))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(6+16))
	buf.Write(pngBuf.Bytes())
	return buf.Bytes()
}

func TestExtractICOAndDecode(t *testing.T) {
	got := Extract("https://zutomayo.net/live/59", []byte(`<link rel="icon" href="/favicon.ico">`))
	if got.IconURL != "https://zutomayo.net/favicon.ico" {
		t.Fatalf("IconURL = %q, want https://zutomayo.net/favicon.ico", got.IconURL)
	}
	// PNG icon must still beat .ico.
	got2 := Extract("https://example.com/", []byte(`<link rel="icon" href="/favicon.ico"><link rel="icon" type="image/png" href="/icon.png">`))
	if got2.IconURL != "https://example.com/icon.png" {
		t.Fatalf("IconURL = %q, want png to beat ico", got2.IconURL)
	}

	ic := image.NewRGBA(image.Rect(0, 0, 16, 16))
	ic.Set(4, 4, color.RGBA{R: 220, G: 140, B: 20, A: 255})
	decoded, err := decodeICO(makePNGInICO(t, ic))
	if err != nil {
		t.Fatalf("decodeICO PNG-in-ICO: %v", err)
	}
	if decoded.Bounds().Dx() != 16 || decoded.Bounds().Dy() != 16 {
		t.Fatalf("decoded size = %v, want 16x16", decoded.Bounds())
	}
}

func TestFetchTargetsFallbacksAndDominantColor(t *testing.T) {
	heroImg := image.NewRGBA(image.Rect(0, 0, 640, 360))
	for y := 0; y < 360; y++ {
		for x := 0; x < 640; x++ {
			heroImg.Set(x, y, color.RGBA{R: 40, G: 95, B: 210, A: 255})
		}
	}
	var heroBuf bytes.Buffer
	_ = png.Encode(&heroBuf, heroImg)

	icoImg := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			icoImg.Set(x, y, color.RGBA{R: 230, G: 170, B: 30, A: 255})
		}
	}
	icoBytes := makePNGInICO(t, icoImg)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fest":
			_, _ = w.Write([]byte(`<meta property="og:image" content="/og.png">`))
		case "/og.png":
			_, _ = w.Write(heroBuf.Bytes())
		case "/tour":
			_, _ = w.Write([]byte(`<link rel="icon" href="/favicon.ico">`))
		case "/favicon.ico":
			if r.Header.Get("X-No-Fav") == "1" {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write(icoBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	st := NewStore()
	st.Now = func() time.Time { return time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC) }
	g := testGetter{client: srv.Client()}

	// Tour with explicit .ico link decodes favicon and extracts its dominant color.
	ok := st.FetchTargets(context.Background(), g, []Target{{ID: "tour:a", OfficialURL: srv.URL + "/tour"}}, false)
	if !ok {
		t.Fatal("expected FetchTargets to run")
	}
	a, found := st.Get("tour:a")
	if !found || a.IconImage == nil || !a.HasThemeColor {
		t.Fatalf("tour:a asset incomplete: found=%v icon=%v hasColor=%v", found, a.IconImage != nil, a.HasThemeColor)
	}

	// Festival with only og:image crops a square IconImage and extracts dominant color.
	// Note: origin /favicon.ico returns icoBytes on shared server, so test squareCropThumb directly too.
	thumb := squareCropThumb(heroImg, IconMaxDim)
	if thumb == nil || thumb.Bounds().Dx() != thumb.Bounds().Dy() {
		t.Fatalf("expected square cropped thumbnail, got %v", thumb)
	}
	if !st.FetchTargets(context.Background(), g, []Target{{ID: "tour:b", OfficialURL: srv.URL + "/fest"}}, false) {
		t.Fatal("expected second FetchTargets pass")
	}
	b, found := st.Get("tour:b")
	if !found || b.HeroImage == nil || !b.HasThemeColor {
		t.Fatalf("tour:b asset incomplete: found=%v hero=%v hasColor=%v", found, b.HeroImage != nil, b.HasThemeColor)
	}
}

func TestExtractMerchRejectionMultiIconAndMicrositeAssets(t *testing.T) {
	bunkaHTML := `
		<link rel="stylesheet" href="/themes/zutomayo/_assets/css/app.css">
		<link rel="stylesheet" href="/themes/zutomayo/_assets/css/bunkadenrai.css?26100301">
		<link rel="apple-touch-icon" sizes="180x180" href="https://zutomayo.net/img/apple-touch-icon.png">
		<link rel="Shortcut Icon" href="/themes/zutomayo/_assets/img/favicon.ico">
		<img src="https://d12oj0i0pu43cb.cloudfront.net/zutomayo.net/share/bunkadenrai/matsuri-area/collab-goods/collabo_item07.jpg" alt="HARUTA logo loafers">
		<img src="/themes/zutomayo/_assets/img/special/bunkadenrai/ttl_bunkadenrai.svg?260617" alt="文禍伝雷">
		<img src="/themes/zutomayo/_assets/img/special/bunkadenrai/ttl_goods.svg" alt="GOODS">
		<img src="/themes/zutomayo/_assets/img/special/bunkadenrai/kv_hanko.png" alt="hanko">
		<img src="/themes/zutomayo/_assets/img/special/bunkadenrai/top_thum.jpg" alt="kv">
	`
	cand := Extract("https://zutomayo.net/bunka-denrai/", []byte(bunkaHTML))
	if cand.LogoURL != "" || cand.LogoAltURL != "" {
		t.Fatalf("merch photo must not match as logo: logo=%q alt=%q", cand.LogoURL, cand.LogoAltURL)
	}
	if len(cand.IconURLs) != 2 || cand.IconURLs[1] != "https://zutomayo.net/themes/zutomayo/_assets/img/favicon.ico" {
		t.Fatalf("expected 2 fallback icons, got %v", cand.IconURLs)
	}
	if cand.TourTitleURL != "https://zutomayo.net/themes/zutomayo/_assets/img/special/bunkadenrai/ttl_bunkadenrai.svg?260617" {
		t.Fatalf("TourTitleURL = %q", cand.TourTitleURL)
	}
	if len(cand.TourIconURLs) == 0 || cand.TourIconURLs[0] != "https://zutomayo.net/themes/zutomayo/_assets/img/special/bunkadenrai/kv_hanko.png" {
		t.Fatalf("TourIconURLs = %v", cand.TourIconURLs)
	}
	if cand.TourHeroURL != "https://zutomayo.net/themes/zutomayo/_assets/img/special/bunkadenrai/top_thum.jpg" {
		t.Fatalf("TourHeroURL = %q", cand.TourHeroURL)
	}
	// Popup KV must be ignored in favor of main tour KV.
	popupHTML := `
		<img src="https://d12oj0i0pu43cb.cloudfront.net/zutomayo.net/share/news/2026/10/nara_popup_kv.jpg">
		<img src="/themes/zutomayo/_assets/img/special/bunkadenrai/top_thum.jpg">
	`
	if got := Extract("https://zutomayo.net/bunka-denrai/", []byte(popupHTML)).TourHeroURL; got != "https://zutomayo.net/themes/zutomayo/_assets/img/special/bunkadenrai/top_thum.jpg" {
		t.Fatalf("popup KV should be skipped, got %q", got)
	}
	for _, gen := range []string{
		"https://clubgnu.com/files/4/n90/renewal2025/ogp.png",
		"https://yorushika.com/ogimg.png",
		"https://zutomayo.net/upload/share/ogpshare3.jpg",
		"https://atarayo-jp.com/s3/skiyaki/uploads/ckeditor/pictures/870395/content_Atarayo__2026_Seat_Map.png",
		"https://s3-reissue.s3.ap-northeast-1.amazonaws.com/rr/wp-content/uploads/RR_Logo_icon.jpg",
	} {
		if !IsGenericShareImage(gen) {
			t.Fatalf("expected generic share image: %q", gen)
		}
	}
	seatMapHTML := `<meta property="og:image" content="https://atarayo-jp.com/content_Atarayo__2026_Seat_Map.png">`
	if got := Extract("https://atarayo-jp.com/live", []byte(seatMapHTML)).HeroURL; got != "" {
		t.Fatalf("seat map og:image must be rejected, got %q", got)
	}
	for _, spec := range []string{
		"https://d12oj0i0pu43cb.cloudfront.net/zutomayo.net/share/apicula-denki/apicula-denki_kv.jpg",
		"https://mrsgreenapple.com/static/mga/feature/shadows_bk5ec6cn/ogp.png",
	} {
		if IsGenericShareImage(spec) {
			t.Fatalf("expected tour-specific poster image: %q", spec)
		}
	}
	if len(cand.CSSURLs) != 1 || !strings.Contains(cand.CSSURLs[0], "bunkadenrai.css") {
		t.Fatalf("CSSURLs = %v", cand.CSSURLs)
	}

	col, ok := ExtractCSSThemeColor([]byte(`.bunkadenrai { background: #7C976C; color: #000; }`), "bunka-denrai")
	if !ok || col != (color.RGBA{R: 0x7C, G: 0x97, B: 0x6C, A: 255}) {
		t.Fatalf("ExtractCSSThemeColor = %+v ok=%v", col, ok)
	}
	colY, ok := ExtractCSSThemeColor([]byte(`.inBox { background: #37587e; color: #fff; }`), "livetour2025_tousaku")
	if !ok || colY != (color.RGBA{R: 0x37, G: 0x58, B: 0x7E, A: 255}) {
		t.Fatalf("ExtractCSSThemeColor .inBox = %+v ok=%v", colY, ok)
	}
	colF, ok := ExtractCSSThemeColor([]byte(`main { background: #d3d0b5; }`), "pwt")
	if !ok || colF != (color.RGBA{R: 0xD3, G: 0xD0, B: 0xB5, A: 255}) {
		t.Fatalf("ExtractCSSThemeColor main = %+v ok=%v", colF, ok)
	}

	// Official microsite CSS background image discovery skips layout frames/items.
	bunkaCSS := `
		.about-top { background-image: url("../img/special/bunkadenrai/bg_about_top.png"); }
		.item { background: url("../img/special/bunkadenrai/bg_item.jpg"); }
		.bunkadenrai { background: url("../img/special/bunkadenrai/bg_green.jpg") repeat; }
	`
	if got := ExtractCSSBackgroundURL("https://zutomayo.net/themes/zutomayo/_assets/css/bunkadenrai.css", []byte(bunkaCSS)); got != "https://zutomayo.net/themes/zutomayo/_assets/img/special/bunkadenrai/bg_green.jpg" {
		t.Fatalf("ExtractCSSBackgroundURL bunkadenrai = %q", got)
	}
	oneroomCSS := `body { background: #5a9fc0 url("../img/common_bgi.webp") center top / cover no-repeat; }`
	if got := ExtractCSSBackgroundURL("https://backnumber.info/static/css/style.css", []byte(oneroomCSS)); got != "https://backnumber.info/static/img/common_bgi.webp" {
		t.Fatalf("ExtractCSSBackgroundURL oneroom = %q", got)
	}
	higedanCSS := `.addPerform { background-image: url('../images/add_perform_bg.jpg'); }`
	if got := ExtractCSSBackgroundURL("https://event.higedan.com/feature/dome/css/style.css", []byte(higedanCSS)); got != "https://event.higedan.com/feature/dome/images/add_perform_bg.jpg" {
		t.Fatalf("ExtractCSSBackgroundURL higedan = %q", got)
	}

	// Sponsor logos must be rejected by both Extract and IsSponsorLogo.
	sponsorHTML := `<img src="/assets/img/logo_suntory03.png" alt="suntory logo">`
	if got := Extract("https://clubgnu.com/10th_KICKOFF/", []byte(sponsorHTML)); got.LogoURL != "" || got.TourTitleURL != "" {
		t.Fatalf("sponsor logo must be rejected, got logo=%q title=%q", got.LogoURL, got.TourTitleURL)
	}
	if !IsSponsorLogo("https://clubgnu.com/assets/img/logo_suntory03.png") {
		t.Fatal("expected IsSponsorLogo to match logo_suntory03.png")
	}
	// Microsite /logo.webp and /logo.svg should be picked up as TourTitleURL.
	kgHTML := `<img src="/files/4/n90/renewal2025/contents/special/10th_oplive/assets/img/logo.webp" alt="KICKOFF">`
	if got := Extract("https://clubgnu.com/10th_KICKOFF/", []byte(kgHTML)).TourTitleURL; got != "https://clubgnu.com/files/4/n90/renewal2025/contents/special/10th_oplive/assets/img/logo.webp" {
		t.Fatalf("KICKOFF TourTitleURL = %q", got)
	}
	bnHTML := `<img src="/static/backnumber/feature/oneroomparty_vol8_Ezv3QX2H/assets/img/logo.svg" alt="one room party">`
	if got := Extract("https://backnumber.info/feature/oneroomparty_vol8", []byte(bnHTML)).TourTitleURL; got != "https://backnumber.info/static/backnumber/feature/oneroomparty_vol8_Ezv3QX2H/assets/img/logo.svg" {
		t.Fatalf("back number TourTitleURL = %q", got)
	}
	// Hollow outlined SVG with both fill and stroke must NOT be treated as monochrome.
	apiculaTitle := []byte(`<svg viewBox="0 0 409 85"><path d="M0 0h10v10" fill="black" fill-opacity="0.55" stroke="#ECEFEE"/></svg>`)
	if SVGIsMonochrome(apiculaTitle) {
		t.Fatal("outlined fill+stroke SVG must not be classified monochrome")
	}

	// Per-pass raw cache must reuse bytes across targets (avoiding 304 empty body).
	sharedHits := 0
	var iconBuf bytes.Buffer
	ic := image.NewRGBA(image.Rect(0, 0, 16, 16))
	_ = png.Encode(&iconBuf, ic)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/p1", "/p2":
			_, _ = w.Write([]byte(`<link rel="icon" href="/missing.png"><link rel="Shortcut Icon" href="/ok.png">`))
		case "/missing.png":
			http.NotFound(w, r)
		case "/ok.png":
			sharedHits++
			if sharedHits > 1 {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			_, _ = w.Write(iconBuf.Bytes())
		}
	}))
	defer srv.Close()
	st := NewStore()
	st.FetchTargets(context.Background(), testGetter{client: srv.Client()}, []Target{
		{ID: "tour:one", OfficialURL: srv.URL + "/p1"},
		{ID: "tour:two", OfficialURL: srv.URL + "/p2"},
	}, true)
	a1, _ := st.Get("tour:one")
	a2, _ := st.Get("tour:two")
	if a1.IconImage == nil || a2.IconImage == nil || sharedHits != 1 {
		t.Fatalf("rawCache failed: hits=%d a1=%v a2=%v", sharedHits, a1.IconImage != nil, a2.IconImage != nil)
	}
}
