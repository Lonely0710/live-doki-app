package updater

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func stubSource(t *testing.T, replies map[string]string) (*source, *[]string) {
	t.Helper()
	var calls []string
	s := &source{target: "darwin-arm64", client: &http.Client{Transport: testTransport(func(r *http.Request) (*http.Response, error) {
		u := r.URL.String()
		calls = append(calls, u)
		b, ok := replies[u]
		if !ok {
			t.Fatalf("unexpected request %s", u)
		}
		if b == "timeout" {
			return nil, context.DeadlineExceeded
		}
		h := make(http.Header)
		code := 200
		if b == "missing" {
			code = 404
		}
		if b == "html" {
			h.Set("Content-Type", "text/html; charset=utf-8")
		}
		return &http.Response{StatusCode: code, Header: h, Body: io.NopCloser(strings.NewReader(b))}, nil
	})}}
	return s, &calls
}

func testFeed(v string) string {
	return fmt.Sprintf(`{"version":%q,"url":"%s/download/v%s/livedoki-%s-darwin-arm64.tar.gz","signature":%q,"size":12}`, v, github, v, v, base64.StdEncoding.EncodeToString(make([]byte, 64)))
}

func TestUpdateSourceManifests(t *testing.T) {
	a, b := testFeed("2.0.9"), testFeed("2.0.10")
	for _, tc := range []struct{ name, mirror, origin, want string }{
		{"identical", a, a, a},
		{"mirror ahead", b, a, b},
		{"stale", a, b, b},
		{"offline origin", a, "timeout", a},
		{"offline Pages", "timeout", a, a},
		{"HTML fallback", "html", b, b},
		{"wrong platform", strings.Replace(a, "darwin-arm64", "windows-amd64", 1), b, b},
		{"unknown host", strings.Replace(a, "github.com", "example.com", 1), b, b},
		{"invalid signature", strings.Replace(a, "AAAA", "!", 1), b, b},
		{"oversized", strings.Repeat(" ", maxManifest) + a, b, b},
		{"both fail", "missing", "{}", ""},
		{"prerelease", testFeed("2.1.0-beta.1"), "missing", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := pages + "/updates/update-darwin-arm64.json"
			s, calls := stubSource(t, map[string]string{first: tc.mirror, github + "/latest/download/update-darwin-arm64.json": tc.origin})
			body, err := s.Manifest(t.Context(), false)
			if len(*calls) == 0 || (*calls)[0] != first {
				t.Fatal(*calls)
			}
			if tc.want == "" && err != nil {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer body.Close()
			data, err := io.ReadAll(body)
			if err != nil || string(data) != tc.want {
				t.Fatalf("manifest = %.150s, err %v", data, err)
			}
		})
	}
}

func TestUpdateSourceDownloads(t *testing.T) {
	for _, file := range []string{"livedoki-2.0.1-darwin-arm64.tar.gz", "livedoki-2.0.0-to-2.0.1-darwin-arm64.delta"} {
		origin := github + "/download/v2.0.1/" + file
		mirror := pages + "/downloads/v2.0.1/" + file
		for _, reply := range []string{"ok", "missing", "html", "timeout"} {
			s, calls := stubSource(t, map[string]string{mirror: reply, origin: "backup"})
			body, err := s.Open(t.Context(), origin)
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(body)
			body.Close()
			want := "backup"
			if reply == "ok" {
				want = "ok"
			}
			if err != nil || string(data) != want || (*calls)[0] != mirror {
				t.Fatalf("unexpected result %s %v %v", data, err, *calls)
			}
		}
	}
	s, calls := stubSource(t, nil)
	if _, err := s.Open(t.Context(), "https://example.org/archive"); err == nil || len(*calls) != 0 {
		t.Fatal("untrusted URL accepted")
	}
}

func TestInstallRetryPinsVersion(t *testing.T) {
	for _, mode := range []string{"interrupted", "bad signature", "new version", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			path := "/v2.0.1/livedoki-2.0.1-darwin-arm64.tar.gz"
			s, calls := stubSource(t, map[string]string{pages + "/downloads" + path: "bad", github + "/download" + path: "good"})
			download := func(ctx context.Context, _ func(int64, int64)) error {
				body, err := s.Open(ctx, github+"/download"+path)
				if err != nil {
					return err
				}
				defer body.Close()
				data, err := io.ReadAll(body)
				if err != nil {
					return err
				}
				if string(data) == "good" {
					return nil
				}
				switch mode {
				case "cancel":
					cancel()
					return ctx.Err()
				case "interrupted":
					return io.ErrUnexpectedEOF
				default:
					return errors.New("bad signature")
				}
			}
			retry := installWithFallback("2.0.1", download, func(ctx context.Context) (*Release, error) {
				if ctx.Value(originOnly{}) == nil || mode == "cancel" {
					t.Fatal("unexpected origin retry")
				}
				v := "2.0.1"
				if mode == "new version" {
					v = "2.0.2"
				}
				return &Release{Version: v, Install: download}, nil
			})
			err := retry(ctx, nil)
			if mode == "new version" || mode == "cancel" {
				if err == nil || len(*calls) != 1 {
					t.Fatal(err, *calls)
				}
			} else if err != nil || len(*calls) != 2 {
				t.Fatal(err, *calls)
			}
		})
	}
}
