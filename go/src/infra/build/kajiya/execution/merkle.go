// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"fmt"
	"os"
	"path/filepath"

	"go.chromium.org/infra/build/kajiya/blobstore"
)

// MaterializeDirectory materializes the *repb.Directory d into the empty directory
// at the given path.
func MaterializeDirectory(cas *blobstore.ContentAddressableStorage, path string, d *KajiyaDirectory, withOutputs bool) error {
	// Materialize all regular input files into the directory.
	for _, f := range d.Files {
		filePath := filepath.Join(path, f.Name)
		if err := MaterializeFile(cas, filePath, f); err != nil {
			return err
		}
	}

	// Create all symlinks.
	for _, sl := range d.Symlinks {
		slPath := filepath.Join(path, sl.Name)
		if err := os.Symlink(sl.Target, slPath); err != nil {
			return fmt.Errorf("failed to create symlink: %w", err)
		}
	}

	// Create all subdirectories.
	for _, sd := range d.Dirs {
		if err := os.Mkdir(filepath.Join(path, sd), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// Create all outputs, if requested.
	if withOutputs {
		if err := CreateOutputDirectories(path, d); err != nil {
			return err
		}
	}

	// Finally, set the directory properties. We have to do this after the files have been
	// materialized, because otherwise the mtime of the directory would be updated to the
	// current time.
	if err := os.Chmod(path, d.UnixMode); err != nil {
		return fmt.Errorf("failed to set mode: %w", err)
	}
	if !d.Mtime.IsZero() {
		if err := os.Chtimes(path, d.Mtime, d.Mtime); err != nil {
			return fmt.Errorf("failed to set mtime: %w", err)
		}
	}

	return nil
}

func CreateOutputDirectories(path string, d *KajiyaDirectory) error {
	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create the parent directories of all outputs under this directory.
	seen := make(map[string]bool)
	for _, output := range d.Outputs {
		dirName := filepath.Dir(output.Name)
		if dirName != "." {
			if _, ok := seen[dirName]; ok {
				continue
			}
			if err := os.MkdirAll(filepath.Join(path, dirName), 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
			seen[dirName] = true
		}
	}
	return nil
}

// MaterializeFile downloads the given file from the CAS and writes it to the given path.
func MaterializeFile(cas *blobstore.ContentAddressableStorage, filePath string, f KajiyaFile) error {
	// Calculate the file permissions from all relevant fields.
	if err := cas.LinkTo(f.Digest, filePath); err != nil {
		return fmt.Errorf("failed to link to file in CAS: %w", err)
	}

	if err := os.Chmod(filePath, f.UnixMode); err != nil {
		return fmt.Errorf("failed to set mode: %w", err)
	}

	if !f.Mtime.IsZero() {
		if err := os.Chtimes(filePath, f.Mtime, f.Mtime); err != nil {
			return fmt.Errorf("failed to set mtime: %w", err)
		}
	}

	return nil
}
