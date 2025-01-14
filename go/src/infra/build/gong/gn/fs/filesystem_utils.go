// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package fs provides representation of GN input files.
package fs

import (
	"runtime"
)

type dotDisposition int

const (
	// The given dot is just part of a filename and is not special.
	notADirectory dotDisposition = iota
	// The given dot is the current directory.
	directoryCur
	// The given dot is the first of a double dot that should take us up one.
	directoryUp
)

// When we find a dot, this function is called with the character following
// that dot to see what it is. The return value indicates what type this dot is
// (see above), and the number of characters in the input that express what we
// found. This code handles the case where the dot is at the end of the
// input.
func classifyAfterDot(path string, afterDot int) (dotDisposition, int) {
	if afterDot == len(path) {
		// Single dot at the end.
		return directoryCur, 1
	}
	if isSlash(path[afterDot]) {
		// Single dot followed by a slash.
		return directoryCur, 2 // Consume the slash
	}
	if path[afterDot] == '.' {
		// Two dots.
		if afterDot+1 == len(path) {
			// Double dot at the end.
			return directoryUp, 2
		}
		if isSlash(path[afterDot+1]) {
			// Double dot followed by a slash.
			return directoryUp, 3
		}
	}
	// The dots are followed by something else, not a directory.
	return notADirectory, 1
}

// Returns if the given character is a slash. This allows both slashes and
// backslashes for consistency between Posix and Windows (as opposed to
// os.PathSeparator which is based on the current platform).
func isSlash(ch byte) bool {
	return ch == '/' || ch == '\\'
}

// EndsWithSlash returns true if the given path ends with a slash.
func EndsWithSlash(path string) bool {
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
	return normalizePathWithSourceRoot(path, sourceRoot, runtime.GOOS == "windows")
}

func normalizePathWithSourceRoot(path, sourceRoot string, isWindows bool) string {
	// topIndex is the first character we can modify in the path. Anything
	// before this indicates where the path is relative to.
	topIndex := 0
	isRelative := true
	if len(path) > 0 && path[0] == '/' {
		isRelative = false
		if len(path) > 1 && path[1] == '/' {
			// Two leading slashes, this is a path into the source dir.
			topIndex = 2
		} else {
			// One leading slash, this is a system-absolute path.
			topIndex = 1
		}
	}

	pathBytes := []byte(path)
	destI := topIndex
	for srcI := topIndex; srcI < len(pathBytes); {
		if pathBytes[srcI] == '.' {
			if srcI == 0 || isSlash(pathBytes[srcI-1]) {
				// Slash followed by a dot, see if it's something special.
				classification, consumedLen := classifyAfterDot(string(pathBytes), srcI+1)
				switch classification {
				case notADirectory:
					// Copy the dot to the output, it means nothing special.
					pathBytes[destI] = pathBytes[srcI]
					destI++
					srcI++
				case directoryCur:
					// Current directory, just skip the input.
					srcI += consumedLen
				case directoryUp:
					// Back up over previous directory component. If we're already
					// at the top, preserve the "..".
					if destI > topIndex {
						// The previous char was a slash, remove it.
						destI--
					}
					if destI == topIndex {
						if isRelative {
							// We're already at the beginning of a relative input, copy the
							// ".." and continue. We need the trailing slash if there was
							// one before (otherwise we're at the end of the input).
							pathBytes[destI] = '.'
							pathBytes[destI+1] = '.'
							destI += 2
							if consumedLen == 3 {
								pathBytes[destI] = '/'
								destI++
							}
							// This also makes a new "root" that we can't delete by
							// going up more levels. Otherwise "../.." would collapse
							// to nothing.
							topIndex = destI
						} else if topIndex == 2 && sourceRoot != "" {
							// |path| was passed in as a source-absolute path. Prepend
							// |source_root| to make |path| absolute. |source_root| must not
							// end with a slash unless we are at root.
							sourceRootLen := len(sourceRoot)

							if isWindows {
								// On Windows, if the source_root does not start with a slash,
								// append one here for consistency.
								if !isSlash(sourceRoot[0]) {
									newPathBytes := append([]byte{'/'}, sourceRoot...)
									newPathBytes = append(newPathBytes, pathBytes...)
									pathBytes = newPathBytes
									sourceRootLen++
								} else {
									newPathBytes := []byte(sourceRoot)
									newPathBytes = append(newPathBytes, pathBytes...)
									pathBytes = newPathBytes
								}

								// Normalize slashes in source root portion.
								for i := 0; i < sourceRootLen; i++ {
									if pathBytes[i] == '\\' {
										pathBytes[i] = '/'
									}
								}
							} else {
								newPathBytes := []byte(sourceRoot)
								newPathBytes = append(newPathBytes, pathBytes...)
								pathBytes = newPathBytes
							}

							// |path| is now absolute, so |top_index| is 1. |dest_i| and
							// |src_i| should be incremented to keep the same relative
							// position. Consume the leading "//" by decrementing |dest_i|.
							topIndex = 1
							destI += sourceRootLen - 2
							srcI += sourceRootLen

							// Just find the previous slash or the beginning of input.
							for destI > topIndex && !isSlash(pathBytes[destI-1]) {
								destI--
							}
						}
						// Otherwise we're at the beginning of a system-absolute path, or
						// a source-absolute path for which we don't know the absolute
						// path. Don't allow ".." to go up another level, and just eat it.
					} else {
						// Just find the previous slash or the beginning of input.
						for destI > 0 && !isSlash(pathBytes[destI-1]) {
							destI--
						}
					}
					srcI += consumedLen
				}
			} else {
				// Dot not preceded by a slash, copy it literally.
				pathBytes[destI] = pathBytes[srcI]
				destI++
				srcI++
			}
		} else if isSlash(pathBytes[srcI]) {
			if srcI > 0 && isSlash(pathBytes[srcI-1]) {
				// Two slashes in a row, skip over it.
				srcI++
			} else {
				// Just one slash, copy it, normalizing to forward slash.
				pathBytes[destI] = '/'
				destI++
				srcI++
			}
		} else {
			// Input nothing special, just copy it.
			pathBytes[destI] = pathBytes[srcI]
			destI++
			srcI++
		}
	}
	return string(pathBytes[:destI])
}
