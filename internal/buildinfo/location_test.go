package buildinfo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallLocation(t *testing.T) {
	for _, tc := range []struct {
		exe, root string
		bundle    bool
	}{
		{"My Apps/LiveDoki.app/Contents/MacOS/LiveDoki", "My Apps/LiveDoki.app", true},
		{"Portable/My LiveDoki/LiveDoki.exe", "Portable/My LiveDoki", false},
		{"Tool.app/Other/MacOS/LiveDoki", "Tool.app/Other/MacOS", false},
		{"build/LiveDoki", "build", false},
	} {
		if root, ok := installRoot(filepath.FromSlash(tc.exe)); root != filepath.FromSlash(tc.root) || ok != tc.bundle {
			t.Errorf("installRoot(%q) = %q, %t", tc.exe, root, ok)
		}
	}
	root, _, err := InstallLocation()
	if err != nil || !filepath.IsAbs(root) {
		t.Fatalf("running installation path = %q, %v", root, err)
	}
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		t.Fatalf("invalid running installation root %q: %v", root, err)
	}
}
