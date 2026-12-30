package crawler

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"livedoki/internal/catalog"
	"livedoki/internal/dedup"
	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

type sonyFixture struct {
	live  string
	calls []string
}

func (f *sonyFixture) Get(_ context.Context, u string) (*sources.Response, error) {
	f.calls = append(f.calls, u)
	text := f.live
	if strings.Contains(u, "/information/") {
		text = `{"items":[{"title":"チケット","link":"/2","article":"受付開始"}]}`
	}
	return &sources.Response{Text: text, URL: u}, nil
}

func sonySource(id string) domain.SourceConfig {
	return domain.SourceConfig{Kind: domain.SourceAPI, Enabled: true, Artist: "Official髭男dism", ID: id, Interval: 6 * time.Hour, Layer: domain.LayerLive, URL: "https://www.sonymusic.co.jp/json/v2/artist/A/" + id + "/start/0/count/50"}
}

const sonyLiveJSON = `{"items":[{"tourName":"DOME TOUR 2027","link":"/1","liveItem":[{"date":"2027.11.13","youbi":"土","area":"福岡県","place":"みずほPayPayドーム福岡","start":"18:00"}]}]}`

func TestSonyBulkReuseDoesNotMoveAutomaticDeadline(t *testing.T) {
	now := time.Date(2027, 11, 12, 12, 0, 0, 0, domain.Tokyo)
	cfg := []domain.SourceConfig{sonySource("live"), sonySource("information")}
	cfg[1].Layer = domain.LayerNews
	g := &sonyFixture{live: sonyLiveJSON}
	makeScheduler := func() *Scheduler {
		s := New(catalog.New(dedup.Options{}), cfg)
		s.Now = func() time.Time { return now }
		s.Getter = g
		return s
	}
	s := makeScheduler()
	runs := s.RunOnce(t.Context())
	if len(runs) != 2 || runs[0].SourceID != "live" || g.calls[0] != cfg[1].URL || len(s.Catalog.Snapshot().Events) != 1 {
		t.Fatalf("%+v %+v", runs, g.calls)
	}
	sts := s.Statuses()
	if sts[0].Next.Equal(sts[1].Next) || sts[1].Next.After(now.Add(cfg[1].Interval)) {
		t.Fatal("feeds should have separate minute slots without a late check")
	}
	data, err := json.Marshal(s.RefreshState())
	if err != nil {
		t.Fatal(err)
	}
	var state RefreshState
	if err = json.Unmarshal(data, &state); err != nil {
		t.Fatal(err)
	}
	restored := makeScheduler()
	restored.RestoreRefreshState(state)
	if len(restored.Due(now)) != 2 {
		t.Fatal("no cached bodies")
	}
	restored.Catalog.Restore(s.Catalog.Announcements())
	restored.RestoreRefreshState(state)
	now = now.Add(time.Second * 30)
	if len(restored.RunOnce(t.Context())) != 0 || len(g.calls) != 2 || !restored.Statuses()[0].Next.Equal(sts[0].Next) || !restored.Statuses()[0].LastSuccess.Equal(sts[0].LastSuccess) {
		t.Fatal("cache hit made a request or forged the last sync time")
	}
	now = now.Add(time.Second * 30)
	if r := restored.RunOnce(t.Context()); len(r) != 1 || r[0].SourceID != "live" || r[0].Fetched != 0 || !r[0].NotModified {
		t.Fatalf("upcoming show %+v", r)
	}
	if r := restored.RefreshSource(t.Context(), "live"); len(r) != 1 || r[0].Fetched != 1 {
		t.Fatalf("forced check %+v", r)
	}
	now = now.Add(5 * time.Minute)
	if len(restored.RunOnce(t.Context())) != 2 {
		t.Fatal("expired bulk cache")
	}
}

func TestRejectedSonyBodyIsRetriedAndRecovers(t *testing.T) {
	g := &sonyFixture{live: sonyLiveJSON}
	s := New(catalog.New(dedup.Options{}), []domain.SourceConfig{sonySource("live")})
	s.Getter = g
	s.RunOnce(t.Context())
	g.live = `{"items":[{"tourName":"DOME TOUR","link":"/1","tourInfo":"メンテナンス中"}]}`
	s.RefreshSource(t.Context(), "live")
	st := s.Statuses()[0]
	if len(st.Warnings) == 0 || len(s.RefreshState().Times) != 0 || len(s.Catalog.Snapshot().Events) != 1 || !st.site.Pending {
		t.Fatalf("bad replacement %+v", st)
	}
	g.live = `{"items":[]}`
	if r := s.RunOnce(t.Context()); len(r) != 1 || r[0].State != domain.SyncFailed || len(s.Catalog.Snapshot().Events) != 1 {
		t.Fatalf("empty list %+v", r)
	}
	g.live = strings.Replace(sonyLiveJSON, "18:00", "19:00", 1)
	if r := s.RunOnce(t.Context()); len(r) != 1 || r[0].Updated != 1 || len(s.Statuses()[0].Warnings) > 0 || s.Catalog.Snapshot().Events[0].StartAt.String() != "19:00" {
		t.Fatalf("recovery %+v", r)
	}
}
