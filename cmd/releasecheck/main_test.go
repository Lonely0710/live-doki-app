package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestSignedRelease(t *testing.T) {
	t.Chdir(t.TempDir())
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.StdEncoding.EncodeToString
	t.Setenv("MYGO_UPDATER_PRIVATE_KEY", encode(priv))
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config{Version: "2.0.0"}
	cfg.Updates.PublicKey = encode(pub)
	cfg.Updates.GitHub = "test/app"
	configData, _ := json.Marshal(cfg)
	write("mygo.json", configData)
	dir := "release"
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	archive := "livedoki-2.0.0-windows-amd64.tar.gz"
	data := []byte("test archive")
	sum := sha256.Sum256(data)
	write(filepath.Join(dir, archive), data)
	manifest, _ := json.Marshal(map[string]any{"version": cfg.Version, "url": "https://github.com/test/app/releases/download/v2.0.0/" + archive, "signature": encode(ed25519.Sign(priv, sum[:])), "size": len(data)})
	write(filepath.Join(dir, "update-windows-amd64.json"), manifest)
	sums := filepath.Join(dir, "SHA256SUMS.txt")
	write(sums, []byte(fmt.Sprintf("%x  %s\n", sum, archive)))
	if err := run(dir, true); err != nil {
		t.Fatal(err)
	}
	if err := run(dir, false); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dir, archive), []byte("bad! archive"))
	if err := run(dir, true); err == nil {
		t.Fatal("signed a corrupt archive")
	}
	write(sums, []byte("altered checksum list, modified after the release signature was created"))
	if err := run(dir, false); err == nil {
		t.Fatal("accepted modified checksums")
	}
}
