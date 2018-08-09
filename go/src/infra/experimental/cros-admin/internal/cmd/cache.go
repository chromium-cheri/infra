package cmd

import (
	"os"
	"path/filepath"
)

// xdgCacheDir returns the cache directory to use, according to XDG
// Base Directory specification.  The directory is created if it does
// not exist.
func xdgCacheDir() (string, error) {
	h := os.Getenv("HOME")
	d := os.Getenv("XDG_CACHE_HOME")
	if d == "" {
		d = filepath.Join(h, ".cache")
	}
	if err := os.MkdirAll(d, 0777); err != nil {
		return "", err
	}
	return d, nil
}
