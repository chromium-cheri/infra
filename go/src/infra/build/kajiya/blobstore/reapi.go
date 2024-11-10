// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package blobstore

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// Proto reads a proto message with the given digest from the CAS and unmarshals it into m.
func (c *ContentAddressableStorage) Proto(d digest.Digest, m proto.Message) error {
	msgBytes, err := c.Get(d)
	if err != nil {
		return fmt.Errorf("failed to get protobuf from CAS: %w", err)
	}
	if err = proto.Unmarshal(msgBytes, m); err != nil {
		return fmt.Errorf("failed to unmarshal protobuf: %w", err)
	}
	return nil
}

// GetAction reads an Action message with the given digest from the CAS.
func (c *ContentAddressableStorage) GetAction(actionDigest digest.Digest) (*repb.Action, error) {
	action := &repb.Action{}
	if err := c.Proto(actionDigest, action); err != nil {
		return nil, fmt.Errorf("failed to get Action message from CAS: %w", err)
	}

	// Verify that the digests are well-formed.
	if _, err := digest.NewFromProto(action.CommandDigest); err != nil {
		return nil, fmt.Errorf("invalid command digest: %w", err)
	}
	if _, err := digest.NewFromProto(action.InputRootDigest); err != nil {
		return nil, fmt.Errorf("invalid input root digest: %w", err)
	}

	// Verify that the timeout is well-formed.
	if action.Timeout != nil {
		if action.Timeout.Seconds < 0 || action.Timeout.Nanos < 0 {
			return nil, fmt.Errorf("timeout is negative")
		}
		if action.Timeout.Nanos > 999_999_999 {
			return nil, fmt.Errorf("timeout nanos is too large")
		}
	}

	// Check that the platform properties are sorted by name. They're allowed to have duplicates.
	if !slices.IsSortedFunc(action.Platform.Properties, func(i, j *repb.Platform_Property) int {
		return strings.Compare(i.Name, j.Name)
	}) {
		return nil, fmt.Errorf("platform properties are not sorted by name")
	}

	return action, nil
}

// GetCommand reads a Command message with the given digest from the CAS.
func (c *ContentAddressableStorage) GetCommand(cmdDigest digest.Digest) (*repb.Command, error) {
	cmd := &repb.Command{}
	if err := c.Proto(cmdDigest, cmd); err != nil {
		return nil, fmt.Errorf("failed to get Command message from CAS: %w", err)
	}

	// Verify that the environment variables are sorted by name and do not contain duplicates.
	for i := 0; i < len(cmd.EnvironmentVariables); i++ {
		envVar := cmd.EnvironmentVariables[i]
		if i > 0 && cmd.EnvironmentVariables[i-1].Name >= envVar.Name {
			return nil, fmt.Errorf("environment variables are not sorted by name or contain duplicates")
		}
	}

	// Verify that the output paths don't have a trailing slash, leading slash, are sorted and don't contain duplicates.
	if len(cmd.OutputPaths) > 0 {
		for i := 0; i < len(cmd.OutputPaths); i++ {
			path := cmd.OutputPaths[i]
			if strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") {
				return nil, fmt.Errorf("output path %q has a leading or trailing slash", path)
			}
			if i > 0 && cmd.OutputPaths[i-1] >= path {
				return nil, fmt.Errorf("output paths are not sorted or contain duplicates")
			}
		}
	} else {
		for i := 0; i < len(cmd.OutputFiles); i++ {
			path := cmd.OutputFiles[i]
			if strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") {
				return nil, fmt.Errorf("output file %q has a leading or trailing slash", path)
			}
			if i > 0 && cmd.OutputFiles[i-1] >= path {
				return nil, fmt.Errorf("output files are not sorted or contain duplicates")
			}
		}
		for i := 0; i < len(cmd.OutputDirectories); i++ {
			path := cmd.OutputDirectories[i]
			if strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") {
				return nil, fmt.Errorf("output directory %q has a leading or trailing slash", path)
			}
			if i > 0 && cmd.OutputDirectories[i-1] >= path {
				return nil, fmt.Errorf("output directories are not sorted or contain duplicates")
			}
		}
	}

	// Check that the working directory is a local path.
	if !filepath.IsLocal(cmd.WorkingDirectory) {
		return nil, fmt.Errorf("working directory %q is not a local path", cmd.WorkingDirectory)
	}

	// Check that the platform properties are sorted by name. They're allowed to have duplicates.
	if !slices.IsSortedFunc(cmd.Platform.Properties, func(i, j *repb.Platform_Property) int {
		return strings.Compare(i.Name, j.Name)
	}) {
		return nil, fmt.Errorf("platform properties are not sorted by name")
	}

	return cmd, nil
}

// GetDirectory reads a Directory message with the given digest from the CAS.
func (c *ContentAddressableStorage) GetDirectory(dirDigest digest.Digest) (*repb.Directory, error) {
	dir := &repb.Directory{}
	if err := c.Proto(dirDigest, dir); err != nil {
		return nil, fmt.Errorf("failed to get Directory message from CAS: %w", err)
	}

	// Verify that the names of all directory entries do not contain path separators or duplicates, that symlinks have
	// non-absolute targets, and that all lists are sorted lexicographically.
	entries := make(map[string]bool)
	for i := 0; i < len(dir.Files); i++ {
		file := dir.Files[i]
		if strings.IndexByte(file.Name, '/') >= 0 {
			return nil, fmt.Errorf("file name %q contains path separators", file.Name)
		}
		if i > 0 && dir.Files[i-1].Name >= file.Name {
			return nil, fmt.Errorf("file names are not sorted")
		}
		if _, ok := entries[file.Name]; ok {
			return nil, fmt.Errorf("duplicate file name %q", file.Name)
		}
		entries[file.Name] = true
		if _, err := digest.NewFromProto(file.Digest); err != nil {
			return nil, fmt.Errorf("invalid file digest: %w", err)
		}
		if !slices.IsSortedFunc(file.NodeProperties.Properties, func(i, j *repb.NodeProperty) int {
			return strings.Compare(i.Name, j.Name)
		}) {
			return nil, fmt.Errorf("file properties are not sorted by name")
		}
	}

	for i := 0; i < len(dir.Symlinks); i++ {
		symlink := dir.Symlinks[i]
		if strings.IndexByte(symlink.Name, '/') >= 0 {
			return nil, fmt.Errorf("symlink name %q contains path separators", symlink.Name)
		}
		if filepath.IsAbs(symlink.Target) {
			return nil, fmt.Errorf("symlink target %q is an absolute path", symlink.Target)
		}
		if i > 0 && dir.Symlinks[i-1].Name >= symlink.Name {
			return nil, fmt.Errorf("symlink names are not sorted")
		}
		if _, ok := entries[symlink.Name]; ok {
			return nil, fmt.Errorf("duplicate symlink name %q", symlink.Name)
		}
		if !slices.IsSortedFunc(symlink.NodeProperties.Properties, func(i, j *repb.NodeProperty) int {
			return strings.Compare(i.Name, j.Name)
		}) {
			return nil, fmt.Errorf("symlink properties are not sorted by name")
		}
		entries[symlink.Name] = true
	}

	for i := 0; i < len(dir.Directories); i++ {
		subDir := dir.Directories[i]
		if strings.IndexByte(subDir.Name, '/') >= 0 {
			return nil, fmt.Errorf("subdirectory name %q contains path separators", subDir.Name)
		}
		if i > 0 && dir.Directories[i-1].Name >= subDir.Name {
			return nil, fmt.Errorf("subdirectory names are not sorted")
		}
		if _, ok := entries[subDir.Name]; ok {
			return nil, fmt.Errorf("duplicate subdirectory name %q", subDir.Name)
		}
		entries[subDir.Name] = true
		if _, err := digest.NewFromProto(subDir.Digest); err != nil {
			return nil, fmt.Errorf("invalid subdirectory digest: %w", err)
		}
	}

	if !slices.IsSortedFunc(dir.NodeProperties.Properties, func(i, j *repb.NodeProperty) int {
		return strings.Compare(i.Name, j.Name)
	}) {
		return nil, fmt.Errorf("directory properties are not sorted by name")
	}

	return dir, nil
}

// FlattenDirectory reads a Directory message with the given digest from the CAS and returns a flat list of it and all
// subdirectories.
func (c *ContentAddressableStorage) FlattenDirectory(rootDigest digest.Digest) (dirs []*repb.Directory, err error) {
	// Create a queue of directories to process and add the root directory.
	dirQueue := []digest.Digest{rootDigest}

	// Iteratively process the directories.
	for len(dirQueue) > 0 {
		// Take a directoryNode from the queue.
		currentDigest := dirQueue[0]
		dirQueue = dirQueue[1:]

		// Get the blob for the directory message from the CAS.
		directoryBlob, err := c.Get(currentDigest)
		if err != nil {
			return nil, status.Errorf(codes.NotFound, "directory not found: %v", err)
		}

		// Unmarshal the directory message.
		directory := &repb.Directory{}
		if err := proto.Unmarshal(directoryBlob, directory); err != nil {
			return nil, status.Errorf(codes.Internal, "failed to unmarshal directory: %v", err)
		}

		// Add the directory to the response.
		dirs = append(dirs, directory)

		// Add all subdirectory nodes to the queue.
		for _, subDirNode := range directory.Directories {
			// Parse the digest.
			subDigest, err := digest.NewFromProto(subDirNode.Digest)
			if err != nil {
				return nil, fmt.Errorf("invalid digest: %v", err)
			}
			dirQueue = append(dirQueue, subDigest)
		}
	}

	return dirs, nil
}
