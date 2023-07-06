// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package actioncache

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	remote "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"google.golang.org/protobuf/proto"
)

type ActionCache interface {
	// Get returns the cached ActionResult for the given digest.
	// If no cached ActionResult exists, nil is returned.
	Get(d digest.Digest) (*remote.ActionResult, error)

	// Put stores the given ActionResult for the given digest.
	Put(d digest.Digest, ar *remote.ActionResult) error

	// Remove deletes the cached ActionResult for the given digest.
	Remove(d digest.Digest) error
}

// localActionCache is a simple ActionCache implementation that stores ActionResults on the local disk.
type localActionCache struct {
	dataDir string
}

// NewLocalActionCache creates a new local ActionCache. The data directory is created if it does not exist.
func NewLocalActionCache(dataDir string) (ActionCache, error) {
	if dataDir == "" {
		return nil, fmt.Errorf("data directory must be specified")
	}

	if err := os.MkdirAll(dataDir, 0777); err != nil {
		return nil, err
	}

	return &localActionCache{
		dataDir: dataDir,
	}, nil
}

// Get returns the cached ActionResult for the given Action digest.
// If no cached ActionResult exists, nil is returned.
func (c *localActionCache) Get(actionDigest digest.Digest) (*remote.ActionResult, error) {
	p := filepath.Join(c.dataDir, actionDigest.Hash)

	// Read the action result for the requested action into a byte slice.
	buf, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	// Unmarshal it into an ActionResult message and return it to the client.
	actionResult := &remote.ActionResult{}
	if err := proto.Unmarshal(buf, actionResult); err != nil {
		return nil, err
	}

	return actionResult, nil
}

// Put stores the given ActionResult for the given digest.
func (c *localActionCache) Put(actionDigest digest.Digest, ar *remote.ActionResult) error {
	// Marshal the action result.
	actionResultRaw, err := proto.Marshal(ar)
	if err != nil {
		return err
	}

	// Store the action result in our action cache.
	f, err := os.CreateTemp(c.dataDir, "tmp_")
	if err != nil {
		return err
	}
	if _, err := f.Write(actionResultRaw); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), filepath.Join(c.dataDir, actionDigest.Hash)); err != nil {
		// TODO: It's possible that on Windows we cannot rename the file to the destination because it already exists.
		// In that case, we should check if the file is identical to the one we're trying to write, and if so, ignore the error.
		return err
	}

	return nil
}

// Remove deletes the cached ActionResult for the given digest.
func (c *localActionCache) Remove(d digest.Digest) error {
	panic("not implemented yet")
}
