// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"google.golang.org/protobuf/proto"
)

// TreeNode represents a node in a directory merkle tree.
type TreeNode struct {
	// The digest of the directory that contains the files and directories of this tree node.
	Digest digest.Digest

	// The relative path in the sandbox of this node.
	Path string

	// The subdirectories of this node.
	Children []*TreeNode

	// The output files of this node, as a map of their parent directories to their names.
	Outputs map[string][]string
}

// populateOutputs populates the "Outputs" of the directory tree specified by its root node
// with the information about the output files and directories of the given command.
func (e *Executor) populateOutputs(cmd *repb.Command, workDir string, root *TreeNode) error {
	// Even though the working directory is not really an output path, by adding
	// it to the output paths we can ensure that it will be created in the
	// sandbox, which is necessary for the command to run.
	if workDir != "." {
		parentNode, relWorkDir := findClosestParentNode(root, workDir)
		if relWorkDir != "" {
			if _, ok := parentNode.Outputs[relWorkDir]; !ok {
				parentNode.Outputs[relWorkDir] = []string{}
			}
		}
	}

	var outputPaths []string
	if cmd.OutputPaths != nil {
		// REAPI v2.1+
		outputPaths = cmd.OutputPaths
	} else {
		// REAPI v2.0 (deprecated, but required for backwards compatibility)
		outputPaths = make([]string, 0, len(cmd.OutputFiles)+len(cmd.OutputDirectories)) //nolint:staticcheck
		outputPaths = append(outputPaths, cmd.OutputFiles...)                            //nolint:staticcheck
		outputPaths = append(outputPaths, cmd.OutputDirectories...)                      //nolint:staticcheck
	}

	for _, outputPath := range outputPaths {
		// Output paths in REAPI are specified relative to the working directory,
		// so we need to join them with the working directory first.
		outputPath = filepath.Join(workDir, outputPath)
		if !filepath.IsLocal(outputPath) {
			return fmt.Errorf("output file %q points outside of input root", outputPath)
		}

		parentNode, relOutputPath := findClosestParentNode(root, outputPath)
		dirName, baseName := filepath.Split(relOutputPath)
		parentNode.Outputs[dirName] = append(parentNode.Outputs[dirName], baseName)
	}

	return nil
}

// findClosestParentNode returns the closest parent node of the given path
// and the path relative to it.
func findClosestParentNode(root *TreeNode, path string) (*TreeNode, string) {
	if pathHasPrefix(path, root.Path) {
		for _, child := range root.Children {
			if pathHasPrefix(path, child.Path) {
				return findClosestParentNode(child, path)
			}
		}
		relPath := path[len(root.Path):]
		if relPath != "" && relPath[0] == '/' {
			relPath = relPath[1:]
		}
		return root, relPath
	}
	return nil, ""
}

// pathHasPrefix reports whether the slash-separated path s
// begins with the elements in prefix.
func pathHasPrefix(s, prefix string) bool {
	if len(s) == len(prefix) {
		return s == prefix
	}
	if prefix == "" {
		return true
	}
	if len(s) > len(prefix) {
		if prefix[len(prefix)-1] == '/' || s[len(prefix)] == '/' {
			return s[:len(prefix)] == prefix
		}
	}
	return false
}

// buildMerkleTree recursively walks through the given directory and builds a
// merkle tree of the directory. The returned slice contains the root directory
// and all subdirectories.
func (e *Executor) buildMerkleTree(path string) (dirs []*repb.Directory, err error) {
	dir := &repb.Directory{}

	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	for _, dirEntry := range dirEntries {
		if dirEntry.IsDir() {
			subDirs, err := e.buildMerkleTree(filepath.Join(path, dirEntry.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to build merkle tree: %w", err)
			}
			d, err := digest.NewFromMessage(subDirs[0])
			if err != nil {
				return nil, fmt.Errorf("failed to get digest: %w", err)
			}
			dir.Directories = append(dir.Directories, &repb.DirectoryNode{
				Name:   dirEntry.Name(),
				Digest: d.ToProto(),
			})
			dirs = append(dirs, subDirs...)
		} else {
			d, err := digest.NewFromFile(filepath.Join(path, dirEntry.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to get digest: %w", err)
			}
			fi, err := dirEntry.Info()
			if err != nil {
				return nil, fmt.Errorf("failed to get file info: %w", err)
			}
			fileNode := &repb.FileNode{
				Name:         dirEntry.Name(),
				Digest:       d.ToProto(),
				IsExecutable: fi.Mode()&0111 != 0,
			}
			err = e.cas.Adopt(d, filepath.Join(path, dirEntry.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to move file into CAS: %w", err)
			}
			dir.Files = append(dir.Files, fileNode)
		}
	}

	dirBytes, err := proto.Marshal(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal directory: %w", err)
	}
	if _, err = e.cas.Put(dirBytes); err != nil {
		return nil, err
	}

	return append([]*repb.Directory{dir}, dirs...), nil
}

func (e *Executor) uploadOutputs() (outputFiles []*repb.OutputFile, outputDirs []*repb.OutputDirectory) {
	for _, outputPath := range outputPaths {
		joinedPath := filepath.Join(workDir, outputPath)
		fi, err := os.Stat(joinedPath)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				// Ignore non-existing output files.
				log.Printf("🚨 output file %q does not exist, ignoring", joinedPath)
				continue
			}
			return nil, fmt.Errorf("failed to stat output path %q: %w", outputPath, err)
		}
		if fi.IsDir() {
			// Upload the directory to the CAS.
			dirs, err := e.buildMerkleTree(joinedPath)
			if err != nil {
				return nil, fmt.Errorf("failed to build merkle tree for %q: %w", outputPath, err)
			}

			tree := repb.Tree{
				Root: dirs[0],
			}
			if len(dirs) > 1 {
				tree.Children = dirs[1:]
			}
			treeBytes, err := proto.Marshal(&tree)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal tree: %w", err)
			}
			d, err := e.cas.Put(treeBytes)
			if err != nil {
				return nil, fmt.Errorf("failed to upload tree to CAS: %w", err)
			}

			actionResult.OutputDirectories = append(actionResult.OutputDirectories, &repb.OutputDirectory{
				Path:                  outputPath,
				TreeDigest:            d.ToProto(),
				IsTopologicallySorted: false,
			})
		} else {
			// Upload the file to the CAS.
			d, err := digest.NewFromFile(joinedPath)
			if err != nil {
				return nil, fmt.Errorf("failed to compute digest of file %q: %w", outputPath, err)
			}
			if err := e.cas.Adopt(d, joinedPath); err != nil {
				return nil, fmt.Errorf("failed to upload file %q to CAS: %w", outputPath, err)
			}

			actionResult.OutputFiles = append(actionResult.OutputFiles, &repb.OutputFile{
				Path:         outputPath,
				Digest:       d.ToProto(),
				IsExecutable: fi.Mode()&0111 != 0,
			})
		}
	}

}
