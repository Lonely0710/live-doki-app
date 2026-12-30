// Package atomicfile replaces local files with completed writes.
package atomicfile

import (
	"crypto/rand"
	"io/fs"
	"os"
	"path/filepath"
)

// Write stages data beside path so a failed write leaves the old file intact.
func Write(path string, data []byte, perm fs.FileMode) error {
	return write(path, data, perm, os.Rename)
}

// Create publishes a new file only if path is still unused. Linking the
// completed file avoids a race between checking for a file and replacing it.
func Create(path string, data []byte, perm fs.FileMode) error {
	return write(path, data, perm, os.Link)
}

func write(path string, data []byte, perm fs.FileMode, publish func(string, string) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// Use the caller's mode (subject to umask) and never reuse a stale file.
	tmp := filepath.Join(dir, "."+rand.Text()+".tmp")
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return publish(tmp, path)
}
