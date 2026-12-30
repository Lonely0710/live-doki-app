package buildinfo

import (
	"encoding/json"
	"os"
	"testing"
)

func TestReleaseMatchesManifest(t *testing.T) {
	b, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(b, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Name != Name {
		t.Fatalf("mygo.json name %q differs from buildinfo.Name %q", manifest.Name, Name)
	}
	if manifest.Version != Version {
		t.Fatalf("mygo.json version %q differs from buildinfo.Version %q", manifest.Version, Version)
	}
}
