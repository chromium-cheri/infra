// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"fmt"
	"infra/build/kajiya/blobstore"
	"path/filepath"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
)

// TreeNodes constructs TreeNode objects.
type TreeNodes struct {
	cas *blobstore.ContentAddressableStorage
}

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

func (t *TreeNodes) fromAction(action *repb.Action) (*TreeNode, error) {
	dirDigest, err := digest.NewFromProto(action.InputRootDigest)
	if err != nil {
		return nil, err
	}

	// Traverse the tree and copy files and directories.
	rootNode := &TreeNode{
		Digest: dirDigest,
		Path:   "",
	}
	stack := []*TreeNode{rootNode}

	// Create a tree of TreeNodes for all inputs of the action.
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// Get the directory message from the repository.
		dir, err := t.cas.GetDirectory(node.Digest)
		if err != nil {
			return nil, err
		}

		for _, d := range dir.Directories {
			childDigest, err := digest.NewFromProto(d.Digest)
			if err != nil {
				return nil, err
			}
			childNode := &TreeNode{
				Digest: childDigest,
				Path:   filepath.Join(node.Path, d.Name),
			}
			node.Children = append(node.Children, childNode)
			stack = append(stack, childNode)
		}
	}

	// Augment the tree with information about the outputs of the action.
	cmdDigest, err := digest.NewFromProto(action.CommandDigest)
	if err != nil {
		return nil, err
	}
	cmd, err := t.cas.GetCommand(cmdDigest)
	if err != nil {
		return nil, err
	}
	if err = rootNode.populateOutputs(cmd); err != nil {
		return nil, err
	}

	return rootNode, nil
}

// populateOutputs populates the "Outputs" of the directory tree specified by its root node
// with the information about the output files and directories of the given command.
func (t *TreeNode) populateOutputs(cmd *repb.Command) error {
	// Even though the working directory is not really an output path, by adding
	// it to the output paths we can ensure that it will be created in the
	// sandbox, which is necessary for the command to run.
	workDir := filepath.Clean(cmd.WorkingDirectory)
	if !filepath.IsLocal(cmd.WorkingDirectory) {
		return fmt.Errorf("working directory %q points outside of input root", cmd.WorkingDirectory)
	}

	if workDir != "." {
		parentNode, relWorkDir := t.findClosestParentNode(workDir)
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
		parentNode, relOutputPath := t.findClosestParentNode(outputPath)
		dirName, baseName := filepath.Split(relOutputPath)
		parentNode.Outputs[dirName] = append(parentNode.Outputs[dirName], baseName)
	}

	return nil
}

// findClosestParentNode returns the closest parent node of the given path
// and the path relative to it.
func (t *TreeNode) findClosestParentNode(path string) (*TreeNode, string) {
	if pathHasPrefix(path, t.Path) {
		for _, child := range t.Children {
			if pathHasPrefix(path, child.Path) {
				return child.findClosestParentNode(path)
			}
		}
		relPath := path[len(t.Path):]
		if relPath != "" && relPath[0] == '/' {
			relPath = relPath[1:]
		}
		return t, relPath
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
