// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"

	"infra/build/kajiya/blobstore"
)

// TreeRepository is a repository for trees. It provides methods for materializing trees in the
// local filesystem, which can then be mounted into an action's input root later.
type TreeRepository struct {
	// Base directory for all trees
	baseDir string

	// The CAS to use for fetching directory protos and files.
	cas *blobstore.ContentAddressableStorage

	// Mutexes for each tree hash, so we can deduplicate concurrent tree fetches.
	materializeMutexes sync.Map

	// We keep a map from repb.Digest.Hash to *repb.Directory, so we can
	// build the tree structure without having to parse the directory protos
	// again or do any kind of I/O.
	materializedTrees sync.Map
}

type TreeNode struct {
	// The digest of the directory that contains the files and directories of this tree node.
	Digest string

	// The relative path in the sandbox of this node.
	Path string

	// Subdirectories inside this directory.
	Children []*TreeNode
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
	}, nil
}

// StageDirectory downloads the given directory from the CAS and writes it to
// the given path. If the directory already exists, it is overwritten.
func (t *TreeRepository) StageDirectory(dirDigest *repb.Digest, path string) ([]digest.Digest, error) {
	// First, ensure that the directory tree has been materialized.
	root, missingBlobs, err := t.materializeDirectory(dirDigest, "")
	if err != nil {
		return nil, fmt.Errorf("failed to materialize directory: %w", err)
	}
	if len(missingBlobs) > 0 {
		return missingBlobs, nil
	}

	// Traverse the tree and copy files and directories.
	stack := []*TreeNode{root}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// Copy the directory from our tree repository to the destination.
		sourceDir := filepath.Join(t.baseDir, node.Digest)
		destDir := filepath.Join(path, node.Path)

		// Copy all files from the source directory to the destination directory.
		dentries, err := os.ReadDir(sourceDir)
		if err != nil {
			return nil, fmt.Errorf("failed to read directory: %w", err)
		}
		for _, d := range dentries {
			srcPath := filepath.Join(sourceDir, d.Name())
			destPath := filepath.Join(destDir, d.Name())
			if d.IsDir() {
				if err := os.Mkdir(destPath, 0755); err != nil {
					return nil, fmt.Errorf("failed to create directory: %w", err)
				}
			} else {
				if err := blobstore.FastCopy(srcPath, destPath); err != nil {
					return nil, fmt.Errorf("failed to create hardlink: %w", err)
				}
			}
		}

		// Add all children to the stack.
		stack = append(stack, node.Children...)
	}

	return nil, nil
}

// materializeDirectory recursively materializes the given directory in the
// local filesystem. The directory itself is created at the given path, and
// all files and subdirectories are created under that path.
func (t *TreeRepository) materializeDirectory(dirDigest *repb.Digest, nodePath string) (node *TreeNode, missingBlobs []digest.Digest, err error) {
	path := filepath.Join(t.baseDir, dirDigest.Hash)
	treeExistsOnDisk := false

	var d *repb.Directory
	v, ok := t.materializedTrees.Load(dirDigest.Hash)
	if ok {
		// If we could load the directory from the map, it means that we already
		// materialized it on disk, so we don't have to do any I/O.
		d = v.(*repb.Directory)
		treeExistsOnDisk = true
	} else {
		// If not, we have to materialize it on disk. We use a mutex to ensure
		// that only one goroutine is materializing the directory at a time.
		materializeMutex, _ := t.materializeMutexes.LoadOrStore(dirDigest.Hash, &sync.Mutex{})
		materializeMutex.(*sync.Mutex).Lock()
		defer materializeMutex.(*sync.Mutex).Unlock()

		// Check again if the directory is already materialized, because another goroutine
		// may have already finished materializing it while we were waiting for the mutex.
		v, ok = t.materializedTrees.Load(dirDigest.Hash)
		if ok {
			d = v.(*repb.Directory)
		}
	}

	node = &TreeNode{
		Digest:   dirDigest.Hash,
		Path:     nodePath,
		Children: make([]*TreeNode, 0),
	}

	// Get the directory message from the CAS.
	if d == nil {
		d = new(repb.Directory)
		if err = t.cas.Proto(dirDigest, d); err != nil {
			if os.IsNotExist(err) {
				missingBlobs = append(missingBlobs, digest.NewFromProtoUnvalidated(dirDigest))
				return nil, missingBlobs, nil
			}
			return nil, nil, fmt.Errorf("failed to get subdirectory: %w", err)
		}

		// While we didn't have the directory in our map, it's possible that the
		// directory was materialized on disk in a previous Kajiya run. If yes,
		// we can just use that directory instead of materializing it again.
		if _, err := os.Stat(path); err == nil {
			treeExistsOnDisk = true
		}
	}

	// If we already have the directory, we just need to materialize the subdirectories
	// and collect the node data and missing blobs.
	if treeExistsOnDisk {
		for _, sdNode := range d.Directories {
			sdNodes, sdMissingBlobs, err := t.materializeDirectory(sdNode.Digest, filepath.Join(nodePath, sdNode.Name))
			if err != nil {
				return nil, nil, fmt.Errorf("failed to materialize subdirectory: %w", err)
			}
			node.Children = append(node.Children, sdNodes)
			missingBlobs = append(missingBlobs, sdMissingBlobs...)
		}
		t.materializedTrees.Store(dirDigest.Hash, d)
		return node, missingBlobs, nil
	}

	// If we get to this point, it means that we actually have to materialize
	// the directory on disk. We do this in a temporary directory first, and
	// then move it to its final location once we're done.
	tmpPath, err := os.MkdirTemp(t.baseDir, "*")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create temporary directory: %w", err)
	}
	defer func() {
		if tmpPath != "" {
			if err := os.RemoveAll(tmpPath); err != nil {
				log.Printf("🚨 failed to remove temporary directory: %v", err)
			}
		}
	}()

	// First, materialize all the input files in the directory.
	for _, fileNode := range d.Files {
		filePath := filepath.Join(tmpPath, fileNode.Name)
		if err := t.materializeFile(filePath, fileNode); err != nil {
			if os.IsNotExist(err) {
				missingBlobs = append(missingBlobs, digest.NewFromProtoUnvalidated(fileNode.Digest))
				continue
			}
			return nil, nil, fmt.Errorf("failed to materialize file: %w", err)
		}
	}

	// Next, materialize all the subdirectories.
	for _, sdNode := range d.Directories {
		sdNodes, sdMissingBlobs, err := t.materializeDirectory(sdNode.Digest, filepath.Join(nodePath, sdNode.Name))
		if err != nil {
			return nil, nil, fmt.Errorf("failed to materialize subdirectory: %w", err)
		}
		node.Children = append(node.Children, sdNodes)
		missingBlobs = append(missingBlobs, sdMissingBlobs...)
		if err := os.Mkdir(filepath.Join(tmpPath, sdNode.Name), 0755); err != nil {
			return nil, nil, fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// Finally, set the directory properties. We have to do this after the files have been
	// materialized, because otherwise the mtime of the directory would be updated to the
	// current time.
	if d.NodeProperties != nil {
		if d.NodeProperties.Mtime != nil {
			time := d.NodeProperties.Mtime.AsTime()
			if err := os.Chtimes(tmpPath, time, time); err != nil {
				return nil, nil, fmt.Errorf("failed to set mtime: %w", err)
			}
		}

		if d.NodeProperties.UnixMode != nil {
			if err := os.Chmod(tmpPath, os.FileMode(d.NodeProperties.UnixMode.Value)); err != nil {
				return nil, nil, fmt.Errorf("failed to set mode: %w", err)
			}
		}
	}

	// If we got here without any missing blobs, we successfully materialized
	// the directory, so we can move it to its final location.
	if len(missingBlobs) == 0 {
		if err := os.Rename(tmpPath, path); err != nil {
			// It's fine if the directory already exists, because it means that
			// another request already materialized it.
			if !os.IsExist(err) {
				return nil, nil, fmt.Errorf("failed to rename directory: %w", err)
			}
		} else {
			// If we moved the directory successfully, we don't need to delete it anymore.
			tmpPath = ""
		}
		t.materializedTrees.Store(dirDigest.Hash, d)
	}

	return node, missingBlobs, nil
}

// materializeFile downloads the given file from the CAS and writes it to the given path.
func (t *TreeRepository) materializeFile(filePath string, fileNode *repb.FileNode) error {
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

	if err := t.cas.LinkTo(fileDigest, filePath); err != nil {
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
