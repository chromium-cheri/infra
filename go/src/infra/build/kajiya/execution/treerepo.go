// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"github.com/puzpuzpuz/xsync/v3"
	"golang.org/x/sync/singleflight"

	"infra/build/kajiya/blobstore"
)

// dirMap is a thread-safe map of directory digests to their corresponding directory messages.
type dirMap *xsync.MapOf[digest.Digest, *repb.Directory]

// TreeRepository is a repository for trees. It provides methods for materializing trees in the
// local filesystem, which can then be mounted into an action's input root later.
type TreeRepository struct {
	// Base directory for all trees
	baseDir string

	// The CAS to use for fetching directory protos and files.
	cas *blobstore.ContentAddressableStorage

	mt *MerkleTrees

	// Synchronization mechanism to prevent multiple concurrent materializations of the same directory.
	materializeSyncer singleflight.Group
}

func newTreeRepository(baseDir string, cas *blobstore.ContentAddressableStorage) (*TreeRepository, error) {
	if baseDir == "" {
		return nil, fmt.Errorf("baseDir must not be empty")
	}

	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %w", baseDir, err)
	}

	return &TreeRepository{
		baseDir: baseDir,
		cas:     cas,
		mt:      &MerkleTrees{cas: cas},
	}, nil
}

// GetPath returns the path on disk where the directory with the given digest is materialized.
func (t *TreeRepository) GetPath(dirDigest digest.Digest) string {
	return filepath.Join(t.baseDir, dirDigest.Hash)
}

// EnsureDirectory ensures that the *repb.Directory for a given digest.Digest, is present in the
// tree repository, including all its subdirectories, materializing them first if necessary.
func (t *TreeRepository) EnsureDirectory(dirDigest digest.Digest) (err error) {
	// Get the directory message from the CAS.
	d, err := t.cas.GetDirectory(dirDigest)
	if err != nil {
		return fmt.Errorf("failed to get directory: %w", err)
	}

	path := t.GetPath(dirDigest)

	// Check if we already have the directory materialized on disk.
	// If yes, we trust its contents and reuse it, instead of materializing it again.
	// We still need to check whether all subdirectories are there, too, though.
	if _, err := os.Stat(path); err == nil {
		return nil
	}

	var tmpPath string
	_, err, _ = t.materializeSyncer.Do(dirDigest.Hash, func() (_ any, err error) {
		// Check again if the directory is already materialized.
		if _, err = os.Stat(path); err == nil {
			return nil, nil
		}

		// We need to actually materialize the directory on disk. We do this in a temporary
		// directory first, and then move it to its final location once we're done.
		tmpPath, err = os.MkdirTemp(t.baseDir, "*")
		if err != nil {
			return nil, fmt.Errorf("failed to create temporary directory: %w", err)
		}

		// Materialize the directory itself.
		if err = t.mt.MaterializeDirectory(tmpPath, d); err != nil {
			if err := os.RemoveAll(tmpPath); err != nil {
				log.Printf("🚨 failed to remove temporary directory: %v", err)
			}
			return nil, fmt.Errorf("failed to materialize directory: %w", err)
		}

		// *Before* moving the materialized to its final path (which signals to future
		// callers that it has been completely materialized including all subdirs), ensure
		// that all subdirectories have also been materialized.
		for _, sd := range d.Directories {
			if err = t.EnsureDirectory(digest.NewFromProtoUnvalidated(sd.Digest)); err != nil {
				return nil, fmt.Errorf("failed to materialize subdirectory: %w", err)
			}
		}

		if err := os.Rename(tmpPath, path); err != nil {
			return nil, fmt.Errorf("failed to rename directory: %w", err)
		}

		return nil, nil
	})
	if err != nil && tmpPath != "" {
		if err := os.RemoveAll(tmpPath); err != nil {
			log.Printf("🚨 failed to remove temporary directory: %v", err)
		}
	}

	return err
}
