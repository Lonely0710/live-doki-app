package sources

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSonyKeepsOnlyUnambiguousDatedNotes(t *testing.T) {
	const note = `<p>京セラドーム大阪</p><p>2026年10月24日（土） 開場 15:30 開演 18:00</p><p>2026年10月25日（日） 開場 14:30 開演 17:00</p>`
	const link = `<a href="https://www.yoasobi-music.jp/special/superplanet/">特設</a>`
	const base = "https://www.sonymusic.co.jp/PR/YOASOBI/live/1"
	var it sonyItem
	if err := json.Unmarshal([]byte(`{"liveItem":[{"date":"2026.10.24","youbi":"土","area":"大阪府","place":"京セラドーム大阪","open":"","start":""}]}`), &it); err != nil {
		t.Fatal(err)
	}
	it.TourInfo = note + link
	if s := it.liveText(base); strings.Count(s, "15:30 / 18:00") != 1 || strings.Contains(s, "17:00") || strings.Count(s, "https://www.yoasobi-music.jp/special/superplanet/") != 1 {
		t.Fatal(s)
	}
	for _, bad := range []string{note + note, strings.ReplaceAll(note, "京セラドーム大阪", "大阪城ホール"), strings.ReplaceAll(note, "2026年", "2025年")} {
		it.TourInfo = bad
		if s := it.liveText(base); strings.Contains(s, "18:00") {
			t.Fatal(s)
		}
	}
	it.TourInfo = note
	it.LiveItem = append(it.LiveItem, it.LiveItem[0])
	if s := it.liveText(base); strings.Contains(s, "18:00") {
		t.Fatal(s)
	}
}

func TestOtherArtistPublicFeature(t *testing.T) {
	const link = "https://band.example/feature/tour_2027/"
	it := sonyItem{TourInfo: `<a href="` + link + `">特設サイト</a><a href="` + link + `">詳細</a><a href="https://band.example/login/">LOGIN</a>`}
	s := it.liveText("https://www.sonymusic.co.jp/artist/band/live/1")
	if strings.Count(s, link) != 1 || strings.Contains(s, "/login/") {
		t.Fatal(s)
	}
}
