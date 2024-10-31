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
	// The CAS to use.
	cas *blobstore.ContentAddressableStorage

	// The TreeRepository to use for fetching directory protos and files.
	treeRepo *TreeRepository

	// The directory of the sandbox.
	dir string

	// The working directory of the action inside the sandbox. Must be either a relative path
	// verified to not point outside the sandbox, or empty to use the root of the sandbox.
	workDir string
}

// StageDirectory downloads the given directory from the CAS and writes it to
// the given path. If the directory already exists, it is overwritten.
func (fs *FilesSandbox) StageInputRoot(dirDigest digest.Digest, path string) (*TreeNode, error) {
	// Traverse the tree and copy files and directories.
	rootNode := &TreeNode{
		Digest: dirDigest,
		Path:   "",
	}
	stack := []*TreeNode{rootNode}

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// Get the directory message from the repository.
		dir, err := fs.cas.GetDirectory(node.Digest)
		if err != nil {
			return err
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

		// Create all symlinks in the destination directory as required.
		for _, sl := range dir.Symlinks {
			destPath := filepath.Join(destDir, sl.Name)
			if err := os.Symlink(sl.Target, destPath); err != nil {
				return fmt.Errorf("failed to create symlink: %w", err)
			}
		}

		// Create all subdirectories and stage them recursively.
		for _, d := range dir.Directories {
			destPath := filepath.Join(destDir, d.Name)
			if err := os.Mkdir(destPath, 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
			childNode := &TreeNode{
				Digest: digest.NewFromProtoUnvalidated(d.Digest),
				Path:   filepath.Join(node.Path, d.Name),
			}
			node.Children = append(node.Children, childNode)
			stack = append(stack, childNode)
		}
	}

	return nil
}

// UseWorkDir sets the working directory of the action inside the sandbox.
func (fs *FilesSandbox) UseWorkDir(workDir string) error {
	if workDir != "." {
		err := os.MkdirAll(filepath.Join(fs.dir, workDir), 0755)
		if err != nil {
			return fmt.Errorf("could not create working directory: %w", err)
		}
	}
	fs.workDir = workDir
	return nil
}

func (fs *FilesSandbox) CreateOutputPaths(node *TreeNode) error {
	for outputDir := range node.Outputs {
		// We need to create the parent directory of each output path, because the command
		// may fail if it doesn't exist.
		path := filepath.Join(fs.dir, node.Path, outputDir)
		if err := os.MkdirAll(path, 0755); err != nil {
			return fmt.Errorf("failed to create directory %q: %w", path, err)
		}
	}
	for _, childNode := range node.Children {
		if err := fs.CreateOutputPaths(childNode); err != nil {
			return err
		}
	}
	return nil
}
