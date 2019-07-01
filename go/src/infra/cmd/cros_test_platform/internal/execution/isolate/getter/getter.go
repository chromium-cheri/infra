// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package getter provides a client to fetch a named file from an isolate.
package getter

import (
	"context"
	"io/ioutil"
	"os"
	"path/filepath"

	"go.chromium.org/luci/client/downloader"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/isolated"
	"go.chromium.org/luci/common/isolatedclient"
)

// Client is a high level client for fetching an individual named file from isolate.
type Client struct {
	c *isolatedclient.Client
}

// New returns a Client interface for downloading files from isolate.
func New(c *isolatedclient.Client) *Client {
	return &Client{c}
}

// GetFile returns the contents of the named file from the given isolate.
func (c *Client) GetFile(ctx context.Context, digest isolated.HexDigest, filePath string) ([]byte, error) {
	dir, err := ioutil.TempDir("", "isolate-getter")
	if err != nil {
		return nil, errors.Annotate(err, "get isolate %s file %s", digest, filePath).Err()
	}

	defer func() {
		err := os.RemoveAll(dir)
		if err != nil {
			// TODO(akeshet): Unclear how we should behave in case of inability
			// to clean up tempdir. Perhaps modifying the GetFile error or
			// silently passing is preferable to panic.
			panic(err)
		}
	}()

	// TODO(akeshet): Add a downloader option to limit to downloading to only
	// a whitelist a file paths, then use that option here.
	dl := downloader.New(ctx, c.c, digest, dir, &downloader.Options{})
	dl.Start()
	e := make(chan error)

	// Start waiting in separate goroutine.
	go func() {
		err := dl.Wait()
		select {
		case e <- err:
		case <-ctx.Done():
		}
	}()

	select {
	case err := <-e:
		if err != nil {
			return nil, errors.Annotate(err, "get isolate %s file %s", digest, filePath).Err()
		}
	case err := <-ctx.Done():
		return nil, errors.Annotate(err, "get isolate %s file %s", digest, filePath).Err()
	}

	path := filepath.Join(dir, filePath)
	bytes, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, errors.Annotate(err, "get isolate %s file %s", digest, filePath).Err()
	}
	return bytes, nil
}
