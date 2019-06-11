// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package artifacts

import (
	"archive/tar"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"go.chromium.org/luci/common/errors"
)

// LocalPaths points to locally downloaded copies of Autotest build artifacts.
type LocalPaths struct {
	// Path to test_suites.tar.bz2
	// This archive contains the test suite definitions and is ~4 MiB.
	TestSuitesArchive string
	// Path to downloaded control_files.tar
	// This archive contains the server-side tests and is ~10 MiB
	ControlFilesArchive string
	// Path to downloaded autotest_packages.tar
	// This archive contains the client-side tests and is (~2 GiB)
	PackagesArchive string
}

// ExtractControlFiles extracts Autotest control files from build artifacts
// downloaded locally.
//
// On success, outdir contains the unarchived control files.
func ExtractControlFiles(paths LocalPaths, outdir string) error {
	var merr errors.MultiError
	if paths.ControlFilesArchive != "" {
		merr = append(merr, untarAll(paths.ControlFilesArchive, filepath.Join(outdir, "control_files")))
	}
	/*
		// FIXME: This is a bz2
		if paths.TestSuitesArchive != "" {
			merr = append(merr, untarAll(paths.TestSuitesArchive, filepath.Join(outdir, "test_suites")))
		}
		if paths.PackagesArchive != "" {
			merr = append(merr, unarchiveTestPackages(paths.PackagesArchive, filepath.Join(outdir, "test_packages")))
		}
	*/
	return unwrapMultiErrorIfNil(merr)
}

// TODO(pprabhu) deduplicate with parser.go
func unwrapMultiErrorIfNil(merr errors.MultiError) errors.MultiError {
	if merr.First() == nil {
		return nil
	}
	return merr
}

// untarAll untars all files from an open tarfile.
//
// This function creates outdir if required.
func untarAll(archive string, outdir string) error {
	r, err := os.Open(archive)
	if err != nil {
		return errors.Annotate(err, "untarAll").Err()
	}
	if err := os.MkdirAll(outdir, 0755); err != nil {
		return errors.Annotate(err, "untarAll").Err()
	}
	if err := untarMatching(r, outdir, regexp.MustCompile(`.*`)); err != nil {
		return errors.Annotate(err, "untarAll from %s", archive).Err()
	}
	return nil
}

func unarchiveTestPackages(archive string, outdir string) error {
	return errors.New("not implemented")
}

// untarMatching untars all files from an open tarfile with paths that match the
// given pattern.
func untarMatching(r io.Reader, outdir string, pattern *regexp.Regexp) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		switch {
		case err == io.EOF:
			// Scanned all files.
			return nil
		case err != nil:
			return errors.Annotate(err, "untarMatching").Err()
		default:
			if pattern.Match([]byte(filepath.Base(h.Name))) {

				if err := extractOne(tr, h, outdir); err != nil {
					return errors.Annotate(err, "untarMatching").Err()
				}
			}
		}
	}
}

func extractOne(r io.Reader, h *tar.Header, outdir string) error {
	t := filepath.Join(outdir, h.Name)
	if h.FileInfo().IsDir() {
		return createDir(t)
	}
	return writeOne(r, t, h.Size)
}

func createDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// writeOne writes one file of given size from an open tarfile to path
//
// This function creates a new file at path.
func writeOne(r io.Reader, path string, size int64) error {
	if err := createContainingDir(path); err != nil {
		return errors.Annotate(err, "writeOne").Err()
	}
	f, err := os.Create(path)
	if err != nil {
		return errors.Annotate(err, "writeOne").Err()
	}

	n, err := io.CopyN(f, r, size)
	if err != nil {
		return errors.Annotate(err, "writeOne to %s", path).Err()
	}
	if n != size {
		return errors.Reason("writeOne to %s: wrote %d bytes, want %d", path, n, size).Err()
	}
	return nil
}

func createContainingDir(path string) error {
	return createDir(filepath.Dir(path))
}
