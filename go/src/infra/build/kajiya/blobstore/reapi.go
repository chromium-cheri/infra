// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package blobstore

import (
	"fmt"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	remote "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"google.golang.org/protobuf/proto"
)

// GetDirectory returns the *remote.Directory with the given digest from the CAS.
func (c *ContentAddressableStorage) GetDirectory(d *remote.Digest) (*remote.Directory, error) {
	dirDigest, err := digest.NewFromProto(d)
	if err != nil {
		return nil, fmt.Errorf("failed to parse directory digest: %w", err)
	}
	dirBytes, err := c.Get(dirDigest)
	if err != nil {
		return nil, fmt.Errorf("failed to get directory from CAS: %w", err)
	}
	dir := &remote.Directory{}
	if err := proto.Unmarshal(dirBytes, dir); err != nil {
		return nil, fmt.Errorf("failed to unmarshal directory: %w", err)
	}
	return dir, nil
}

// GetCommand returns the *remote.Command with the given digest from the CAS.
func (c *ContentAddressableStorage) GetCommand(d *remote.Digest) (*remote.Command, error) {
	cmdDigest, err := digest.NewFromProto(d)
	if err != nil {
		return nil, fmt.Errorf("failed to parse command digest: %w", err)
	}
	cmdBytes, err := c.Get(cmdDigest)
	if err != nil {
		return nil, fmt.Errorf("failed to get command from CAS: %w", err)
	}
	cmd := &remote.Command{}
	if err := proto.Unmarshal(cmdBytes, cmd); err != nil {
		return nil, fmt.Errorf("failed to unmarshal command: %w", err)
	}
	return cmd, nil
}
