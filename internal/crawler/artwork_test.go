package crawler

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

func TestArtworkReadLimit(t *testing.T) {
	f := NewFetcher()
	body := make([]byte, (4<<20)+1)
	for _, art := range []bool{true, false} {
		resp := &http.Response{Body: io.NopCloser(bytes.NewReader(body))}
		if _, err := f.read(resp, art); (err == nil) != art {
			t.Fatalf("artwork=%v err=%v", art, err)
		}
	}
	f.MaxBytes = 512
	if _, err := f.read(&http.Response{Body: io.NopCloser(bytes.NewReader(body))}, true); err == nil {
		t.Fatal("custom limit was ignored")
	}
}
