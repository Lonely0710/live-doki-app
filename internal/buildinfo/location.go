package buildinfo

import (
	"os"
	"path/filepath"
	"strings"
)

// InstallLocation returns the running app bundle or, for a standalone
// executable, its containing directory. The launch directory is unrelated.
func InstallLocation() (root string, bundle bool, err error) {
	exe, err := os.Executable()
	if err != nil {
		return "", false, err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	root, bundle = installRoot(exe)
	return root, bundle, nil
}

func installRoot(exe string) (string, bool) {
	dir := filepath.Dir(exe)
	contents := filepath.Dir(dir)
	app := filepath.Dir(contents)
	if filepath.Base(dir) == "MacOS" && filepath.Base(contents) == "Contents" && strings.EqualFold(filepath.Ext(app), ".app") {
		return app, true
	}
	return dir, false
}
