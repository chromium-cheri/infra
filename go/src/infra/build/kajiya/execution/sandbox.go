// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"fmt"
	"infra/build/kajiya/blobstore"
	"os"
	"path/filepath"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
)

// FilesSandbox is a sandbox using regular files to materialize a Tree recursively on disk.
type FilesSandbox struct {
	// The TreeRepository to use for fetching directory protos and files.
	treeRepo *TreeRepository
}

// StageDirectory downloads the given directory from the CAS and writes it to
// the given path. If the directory already exists, it is overwritten.
func (fs *FilesSandbox) BuildSandbox(dirDigest digest.Digest, path string) error {
	// Traverse the tree and copy files and directories.
	stack := []*TreeNode{{
		Digest: dirDigest,
		Path:   "",
	}}

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// Get the directory message from the repository.
		dir, ok := fs.treeRepo.dirs.Load(node.Digest)
		if !ok {
			return fmt.Errorf("directory not found in repository: %v", node.Digest)
		}

		// Copy the directory from our tree repository to the destination.
		sourceDir := fs.treeRepo.GetPath(node.Digest)
		destDir := filepath.Join(path, node.Path)

		// Copy all files from the source directory to the destination directory.
		for _, f := range dir.Files {
			srcPath := filepath.Join(sourceDir, f.Name)
			destPath := filepath.Join(destDir, f.Name)
			if err := blobstore.FastCopy(srcPath, destPath); err != nil {
				return fmt.Errorf("failed to copy file: %w", err)
			}
		}

		// Copy all symlinks from the source directory to the destination directory.
		for _, sl := range dir.Symlinks {
			destPath := filepath.Join(destDir, sl.Name)
			if err := os.Symlink(sl.Target, destPath); err != nil {
				return fmt.Errorf("failed to create symlink: %w", err)
			}
		}

		// Copy all subdirectories from the source directory to the destination directory.
		for _, d := range dir.Directories {
			destPath := filepath.Join(destDir, d.Name)
			if err := os.Mkdir(destPath, 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
			stack = append(stack, &TreeNode{
				Digest: digest.NewFromProtoUnvalidated(d.Digest),
				Path:   filepath.Join(node.Path, d.Name),
			})
		}
	}

	return nil
}
