// Command releasecheck authenticates the checksum list used by the Pages
// mirror. MyGo independently checks each installed archive and delta.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type config struct {
	Version string
	Updates struct{ PublicKey, GitHub string }
}

type file struct {
	URL, Signature string
	Size           int64
}

// MyGo signs the SHA-256 digest, not the compressed archive itself.
func verifyFiles(dir string, cfg config, pub ed25519.PublicKey) error {
	manifests, err := filepath.Glob(filepath.Join(dir, "update-*.json"))
	if err != nil {
		return err
	}
	if len(manifests) == 0 {
		return errors.New("missing update manifests")
	}
	prefix := "https://github.com/" + cfg.Updates.GitHub + "/releases/download/v" + cfg.Version + "/"
	for _, name := range manifests {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		var m struct {
			file
			Version string
			Deltas  []file
		}
		target := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(name), "update-"), ".json")
		if json.Unmarshal(data, &m) != nil || m.Version != cfg.Version || m.URL != prefix+"livedoki-"+cfg.Version+"-"+target+".tar.gz" {
			return fmt.Errorf("invalid version or archive URL in %s", name)
		}
		for _, f := range append([]file{m.file}, m.Deltas...) {
			base := filepath.Base(f.URL)
			if f.URL != prefix+base || !strings.HasPrefix(base, "livedoki-") {
				return fmt.Errorf("unexpected update URL in %s", name)
			}
			archive, err := os.ReadFile(filepath.Join(dir, base))
			if err != nil {
				return err
			}
			sig, err := base64.StdEncoding.DecodeString(f.Signature)
			sum := sha256.Sum256(archive)
			if err != nil || f.Size != int64(len(archive)) || !ed25519.Verify(pub, sum[:], sig) {
				return fmt.Errorf("invalid MyGo signature or size for %s", base)
			}
		}
	}
	return nil
}

func run(dir string, sign bool) error {
	data, err := os.ReadFile("mygo.json")
	if err != nil {
		return err
	}
	var cfg config
	if err = json.Unmarshal(data, &cfg); err != nil {
		return err
	}
	pub, err := base64.StdEncoding.DecodeString(cfg.Updates.PublicKey)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("invalid updates.publicKey")
	}
	path := filepath.Join(dir, "SHA256SUMS.txt")
	list, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// Sign the complete text separately from the 32-byte MyGo digests.
	if len(list) < 65 {
		return errors.New("empty or truncated checksum list")
	}
	if sign {
		if err := verifyFiles(dir, cfg, pub); err != nil {
			return err
		}
		key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("MYGO_UPDATER_PRIVATE_KEY")))
		if err != nil || len(key) != ed25519.PrivateKeySize {
			return errors.New("invalid update signing key")
		}
		private := ed25519.NewKeyFromSeed(key[:ed25519.SeedSize])
		if !private.Equal(ed25519.PrivateKey(key)) || !private.Public().(ed25519.PublicKey).Equal(ed25519.PublicKey(pub)) {
			return errors.New("update signing key does not match mygo.json")
		}
		sig := ed25519.Sign(private, list)
		return os.WriteFile(path+".sig", []byte(base64.StdEncoding.EncodeToString(sig)+"\n"), 0644)
	}
	encoded, err := os.ReadFile(path + ".sig")
	if err != nil {
		return err
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
	if err != nil || !ed25519.Verify(pub, list, sig) {
		return errors.New("invalid SHA256SUMS.txt signature")
	}
	return nil
}

func main() {
	sign := flag.Bool("sign", false, "check MyGo files and sign the checksum list")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: releasecheck [-sign] directory")
	}
	if err := run(flag.Arg(0), *sign); err != nil {
		log.Fatal(err)
	}
}
