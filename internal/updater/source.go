package updater

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"go/version"
	"io"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"livedoki/locales"
)

const (
	pages        = "https://jpop-live-calendar.pages.dev"
	github       = "https://github.com/Lonely0710/live-doki-app/releases"
	legacyGitHub = "https://github.com/Lonely0710/jpop-live-calendar/releases"
	maxManifest  = 1 << 20
)

// Keep GitHub URLs in the signed release assets. Only the transport changes.
type source struct {
	target string
	client *http.Client
}

// NewSource serves stable releases from Pages with a GitHub fallback.
func NewSource() mygo.UpdateSource {
	return &source{target: runtime.GOOS + "-" + runtime.GOARCH, client: &http.Client{
		Timeout: 5 * time.Minute,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if r.URL.Scheme != "https" || len(via) >= 10 {
				return errors.New(locales.UpdaterInvalidRedirect())
			}
			return nil
		},
	}}
}

type originOnly struct{}
type downloadAttempt struct{ mirrored bool }

type installFunc = func(context.Context, func(int64, int64)) error

// A dropped stream or a bad signature can only be detected after Open.
// Retry once from GitHub, never switching the version the user approved.
func installWithFallback(v string, install installFunc, check func(context.Context) (*Release, error)) installFunc {
	return func(ctx context.Context, progress func(int64, int64)) error {
		attempt := new(downloadAttempt)
		err := install(context.WithValue(ctx, downloadAttempt{}, attempt), progress)
		var pathErr *os.PathError
		if err == nil || ctx.Err() != nil || !attempt.mirrored || errors.As(err, &pathErr) || ctx.Value(originOnly{}) != nil {
			return err
		}
		direct := context.WithValue(ctx, originOnly{}, true)
		release, checkErr := check(direct)
		if checkErr != nil || release == nil || release.Version != v {
			return errors.Join(err, checkErr)
		}
		return release.Install(direct, progress)
	}
}

func (s *source) get(ctx context.Context, addr string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	// A missing asset on Pages can return the site's HTML with status 200.
	if resp.StatusCode != http.StatusOK || strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
		resp.Body.Close()
		return nil, errors.New(locales.UpdaterResourceUnavailable(addr, resp.Status))
	}
	return resp, nil
}

type artifact struct {
	URL       string
	Size      int64
	Signature string
	From      string
}

type manifest struct {
	artifact
	Version string
	Deltas  []artifact
}

var stable = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// Accept only release files for this app, version and target. The older
// repository name remains in the published 1.2.1 manifest.
func (s *source) validFile(v string, a artifact) bool {
	sig, err := base64.StdEncoding.DecodeString(a.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize || a.Size <= 0 || a.Size > 1<<30 {
		return false
	}
	repo, slug := github, "livedoki"
	if v == "1.2.1" {
		repo, slug = legacyGitHub, "live-calendar"
	}
	base := repo + "/download/v" + v + "/" + slug + "-"
	if a.From != "" {
		return stable.MatchString(a.From) && a.URL == base+a.From+"-to-"+v+"-"+s.target+".delta"
	}
	return a.URL == base+v+"-"+s.target+".tar.gz"
}

func (s *source) read(ctx context.Context, addr string, timeout time.Duration) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	resp, err := s.get(ctx, addr)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxManifest+1))
	if err != nil {
		return nil, "", err
	}
	var m manifest
	if len(b) > maxManifest || json.Unmarshal(b, &m) != nil || !stable.MatchString(m.Version) || m.From != "" || !s.validFile(m.Version, m.artifact) {
		return nil, "", errors.New(locales.UpdaterInvalidManifest())
	}
	for _, d := range m.Deltas {
		if d.From == "" || !s.validFile(m.Version, d) {
			return nil, "", errors.New(locales.UpdaterInvalidDeltaManifest())
		}
	}
	return b, m.Version, nil
}

func (s *source) Manifest(ctx context.Context, _ bool) (io.ReadCloser, error) {
	name := "update-" + s.target + ".json"
	var mirror []byte
	var mv string
	var mirrorErr error
	timeout := 12 * time.Second
	if ctx.Value(originOnly{}) == nil {
		mirror, mv, mirrorErr = s.read(ctx, pages+"/updates/"+name, 4*time.Second)
		if mirrorErr == nil {
			// Pages may still have the previous release. A slow origin must
			// not prevent a valid mirrored update from being offered.
			timeout = 3 * time.Second
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	origin, ov, err := s.read(ctx, github+"/latest/download/"+name, timeout)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if mirror != nil && (err != nil || version.Compare("go"+mv, "go"+ov) > 0 || bytes.Equal(mirror, origin)) {
		return io.NopCloser(bytes.NewReader(mirror)), nil
	}
	if err != nil {
		return nil, errors.Join(mirrorErr, err)
	}
	return io.NopCloser(bytes.NewReader(origin)), nil
}

type cancelBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b cancelBody) Close() error {
	b.cancel()
	return b.ReadCloser.Close()
}

// Only MyGo calls Open, with the artifact URLs checked above. Preserve
// streaming progress and let MyGo verify both full archives and deltas.
func (s *source) Open(ctx context.Context, addr string) (io.ReadCloser, error) {
	file, ok := strings.CutPrefix(addr, github+"/download/")
	if !ok {
		file, ok = strings.CutPrefix(addr, legacyGitHub+"/download/v1.2.1/")
		file = "v1.2.1/" + file
	}
	if !ok || strings.ContainsAny(file, "?#%") || strings.Contains(file, "..") || strings.Count(file, "/") != 1 {
		return nil, errors.New(locales.UpdaterInvalidPackageUrl())
	}
	if ctx.Value(originOnly{}) == nil {
		attempt, cancel := context.WithTimeout(ctx, 60*time.Second)
		resp, err := s.get(attempt, pages+"/downloads/"+file)
		if err == nil {
			if a, ok := ctx.Value(downloadAttempt{}).(*downloadAttempt); ok {
				a.mirrored = true
			}
			return cancelBody{resp.Body, cancel}, nil
		}
		cancel()
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	resp, err := s.get(ctx, addr)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}
