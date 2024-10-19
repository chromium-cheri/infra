// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"google.golang.org/protobuf/proto"
)

// OutputPaths is a map of mount points -> parent directories -> list of output files and directories.
type OutputPaths map[*TreeNode]map[string][]string

// getOutputPaths returns the list of output paths from the given command.
// The caller is responsible for ensuring that the working directory is
// inside the input root and normalized by calling filepath.Clean.
func (e *Executor) getOutputPaths(cmd *repb.Command, workDir string, root *TreeNode) (outputs OutputPaths, err error) {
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

	outputs = make(OutputPaths)

	// Even though the working directory is not really an output path, by adding
	// it to the output paths we can ensure that it will be created in the
	// sandbox, which is necessary for the command to run.
	if workDir != "." {
		parentNode, relWorkDir := findClosestParentNode(root, workDir)
		if relWorkDir != "" {
			if _, ok := outputs[parentNode]; !ok {
				outputs[parentNode] = make(map[string][]string)
			}
			outputs[parentNode][relWorkDir] = []string{}
		}
	}

	for _, outputPath := range outputPaths {
		// Output paths in REAPI are specified relative to the working directory,
		// so we need to join them with the working directory first.
		outputPath = filepath.Join(workDir, outputPath)
		if !filepath.IsLocal(outputPath) {
			return nil, fmt.Errorf("output file %q points outside of input root", outputPath)
		}

		parentNode, relOutputPath := findClosestParentNode(root, outputPath)
		parentDir, baseName := filepath.Split(relOutputPath)
		if _, ok := outputs[parentNode]; !ok {
			outputs[parentNode] = make(map[string][]string)
		}
		outputs[parentNode][parentDir] = append(outputs[parentNode][parentDir], baseName)
	}
	return outputs, nil
}

// findClosestParentNode returns the closest parent node of the given path
// and the path relative to it.
func findClosestParentNode(root *TreeNode, path string) (*TreeNode, string) {
	if pathHasPrefix(path, root.Path) {
		// FIXME
		// for _, child := range root.Children {
		// 	if pathHasPrefix(path, child.Path) {
		// 		return findClosestParentNode(child, path)
		// 	}
		// }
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
