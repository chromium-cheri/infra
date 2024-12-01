// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package blobstore

import (
	"fmt"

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
	return action, nil
}

// GetCommand reads a Command message with the given digest from the CAS.
func (c *ContentAddressableStorage) GetCommand(cmdDigest digest.Digest) (*repb.Command, error) {
	cmd := &repb.Command{}
	if err := c.Proto(cmdDigest, cmd); err != nil {
		return nil, fmt.Errorf("failed to get Command message from CAS: %w", err)
	}
	return cmd, nil
}

// GetDirectory reads a Directory message with the given digest from the CAS.
func (c *ContentAddressableStorage) GetDirectory(dirDigest digest.Digest) (*repb.Directory, error) {
	dir := &repb.Directory{}
	if err := c.Proto(dirDigest, dir); err != nil {
		return nil, fmt.Errorf("failed to get Directory message from CAS: %w", err)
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
