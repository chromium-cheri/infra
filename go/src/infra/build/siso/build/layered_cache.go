// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"context"
	"errors"
	"io/fs"

	rpb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/build/siso/build/cachestore"
	"infra/build/siso/reapi/digest"
)

// LayeredCache is a multi-layer cache. It will attempt to read from caches in
// priority order, and when writing, attempts to write to all caches.
type LayeredCache struct {
	// The caches here are ordered by priority (higher priority first).
	// Guaranteed to be non-empty by API contract.
	caches []cachestore.CacheStore
}

// AppendCacheLayer works the same as append, but for caches. It creates a new
// layered cache with an extra layer attached.
func AppendCacheLayer(lc *LayeredCache, cache cachestore.CacheStore) *LayeredCache {
	if lc == nil {
		return &LayeredCache{caches: []cachestore.CacheStore{cache}}
	}
	return &LayeredCache{caches: append(lc.caches, cache)}
}

func isNotExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || status.Code(err) == codes.NotFound
}

// GetActionResult gets the action result of the action identified by the digest.
func (lc *LayeredCache) GetActionResult(ctx context.Context, d digest.Digest) (ar *rpb.ActionResult, err error) {
	for _, cache := range lc.caches {
		ar, err = cache.GetActionResult(ctx, d)
		if err == nil || !isNotExist(err) {
			return ar, err
		}
	}
	return ar, err
}

// GetContent gets the content of the file identified by the digest.
func (lc *LayeredCache) GetContent(ctx context.Context, d digest.Digest, f string) (content []byte, err error) {
	for _, cache := range lc.caches {
		content, err = cache.GetContent(ctx, d, f)
		if err == nil || !isNotExist(err) {
			return content, err
		}
	}
	return content, err
}

// SetContent sets the content of the file identified by the digest.
func (lc *LayeredCache) SetContent(ctx context.Context, d digest.Digest, f string, content []byte) error {
	// TODO: For now, this writes to all caches.
	// A future optimization would be to only write to the first layer, and
	// trigger an upload to remote layers in another thread.
	for _, cache := range lc.caches {
		if err := cache.SetContent(ctx, d, f, content); err != nil {
			return err
		}
	}
	return nil
}

// HasContent checks whether content of the digest exists in the cache.
func (lc *LayeredCache) HasContent(ctx context.Context, d digest.Digest) bool {
	for _, cache := range lc.caches {
		if cache.HasContent(ctx, d) {
			return true
		}
	}
	return false
}

// Source returns digest source for the name identified by the digest.
func (lc *LayeredCache) Source(ctx context.Context, d digest.Digest, f string) digest.Source {
	for _, cache := range lc.caches[:len(lc.caches)-1] {
		if cache.HasContent(ctx, d) {
			return cache.Source(ctx, d, f)
		}
	}
	return lc.caches[len(lc.caches)-1].Source(ctx, d, f)
}
