// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"errors"
	"fmt"
	"infra/build/kajiya/blobstore"
	"os"
	"path/filepath"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
)

type MerkleTrees struct {
	cas *blobstore.ContentAddressableStorage
}

// MaterializeDirectory materializes the *repb.Directory d into the empty directory
// at the given path.
func (m *MerkleTrees) MaterializeDirectory(path string, d *repb.Directory) error {
	var missingBlobs []digest.Digest

	// Materialize all regular input files into the directory.
	for _, f := range d.Files {
		filePath := filepath.Join(path, f.Name)
		if err := m.MaterializeFile(filePath, f); err != nil {
			var mberr *blobstore.MissingBlobsError
			if errors.As(err, &mberr) {
				missingBlobs = append(missingBlobs, mberr.Blobs...)
				continue
			}
			return fmt.Errorf("failed to materialize file: %w", err)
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
	for _, sd := range d.Directories {
		if err := os.Mkdir(filepath.Join(path, sd.Name), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// Finally, set the directory properties. We have to do this after the files have been
	// materialized, because otherwise the mtime of the directory would be updated to the
	// current time.
	if d.NodeProperties != nil {
		if d.NodeProperties.UnixMode != nil {
			if err := os.Chmod(path, os.FileMode(d.NodeProperties.UnixMode.Value)); err != nil {
				return fmt.Errorf("failed to set mode: %w", err)
			}
		}

		if d.NodeProperties.Mtime != nil {
			time := d.NodeProperties.Mtime.AsTime()
			if err := os.Chtimes(path, time, time); err != nil {
				return fmt.Errorf("failed to set mtime: %w", err)
			}
		}
	}

	// If any blobs are missing, we report them and discard the (incomplete) directory
	// we just materialized. The caller will have to retry the materialization later.
	if len(missingBlobs) > 0 {
		return &blobstore.MissingBlobsError{Blobs: missingBlobs}
	}

	return nil
}

// MaterializeFile downloads the given file from the CAS and writes it to the given path.
func (m *MerkleTrees) MaterializeFile(filePath string, fileNode *repb.FileNode) error {
	fileDigest, err := digest.NewFromProto(fileNode.Digest)
	if err != nil {
		return fmt.Errorf("failed to parse file digest: %w", err)
	}

	// Calculate the file permissions from all relevant fields.
	perm := os.FileMode(0644)
	if fileNode.NodeProperties != nil && fileNode.NodeProperties.UnixMode != nil {
		perm = os.FileMode(fileNode.NodeProperties.UnixMode.Value)
	}
	if fileNode.IsExecutable {
		perm |= 0111
	}

	if err := m.cas.LinkTo(fileDigest, filePath); err != nil {
		return fmt.Errorf("failed to link to file in CAS: %w", err)
	}

	if err := os.Chmod(filePath, perm); err != nil {
		return fmt.Errorf("failed to set mode: %w", err)
	}

	if fileNode.NodeProperties != nil && fileNode.NodeProperties.Mtime != nil {
		time := fileNode.NodeProperties.Mtime.AsTime()
		if err := os.Chtimes(filePath, time, time); err != nil {
			return fmt.Errorf("failed to set mtime: %w", err)
		}
	}

	return nil
}
