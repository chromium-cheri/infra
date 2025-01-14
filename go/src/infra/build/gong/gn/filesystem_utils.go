// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gn

import (
	"path/filepath"
	"strings"
)

func endsWithSlash(path string) bool {
	return path != "" && path[len(path)-1] == '/'
}

// NormalizePath collapses "." and sequential "/"s and evaluates "..". |path| may be
// system-absolute, source-absolute, or relative. |path| will retain its relativity,
// use NormalizePathWithSourceRoot if a different source root is desired.
func NormalizePath(path string) string {
	return NormalizePathWithSourceRoot(path, "")
}

// NormalizePathWithSourceRoot is same as NormalizePath, but if |path| is source-absolute
// and |sourceRoot| is non-empty, |path| may be system absolute after this
// function returns, if |path| references the filesystem outside of
// |sourceRoot| (ex. path = "//.."). In this case on Windows, |path| will have
// a leading slash. Otherwise, |path| will retain its relativity. |sourceRoot|
// must not end with a slash.
func NormalizePathWithSourceRoot(path, sourceRoot string) string {
	// We will rely on filepath.Clean, but for GN compatibility need to handle
	// paths prefixed with "//" and also retain trailing slashes.
	isAbsolute := false
	trailingSlash := false
	if strings.HasPrefix(path, "//") {
		isAbsolute = true
		path = strings.TrimPrefix(path, "/")
	}
	if endsWithSlash(path) {
		trailingSlash = true
	}

	// Backslash normalization.
	// filepath.ToSlash only converts os.PathSeparator, but GN localizes all
	// backslashes on unix to forward slashes as well. So always convert
	// regardless of what runtime.GOOS is.
	if strings.IndexByte(path, '\\') > -1 {
		n := []byte(path)
		for i := range n {
			if n[i] == '\\' {
				n[i] = '/'
			}
		}
		path = string(n)
	}

	path = filepath.Clean(path)
	// filepath.Clean will return "." if the result is empty.
	// However, GN normalization should result in an empty path.
	if path == "." {
		return ""
	}

	// Restore absolute paths and trailing slashes.
	if isAbsolute {
		path = "/" + path
	}
	if trailingSlash {
		path = path + "/"
	}
	return path
}
