// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cachestore provides the interface CacheStore. It's in its own package
// to break a dependency loop.
package cachestore

import (
	"context"
	"io"

	rpb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"infra/build/siso/o11y/trace"
	"infra/build/siso/reapi/retry"

	"infra/build/siso/reapi/digest"
)

// CacheStore is an interface of cache store.
type CacheStore interface {
	// GetActionResult gets the action result of the action identified by the digest.
	GetActionResult(context.Context, digest.Digest) (*rpb.ActionResult, error)
	// GetContent gets the content of the file identified by the digest.
	GetContent(context.Context, digest.Digest, string) ([]byte, error)
	// SetContent sets the content of the file identified by the digest.
	SetContent(context.Context, digest.Digest, string, []byte) error
	// SetAllContent fills the cache with every value in the digest.
	// It returns the number of entries in the store that were cached.
	SetAllContent(context.Context, *digest.Store) (int, error)
	// HasContent checks whether content of the digest exists in the cache.
	HasContent(context.Context, digest.Digest) bool

	// Source returns digest source for the name identified by the digest.
	Source(context.Context, digest.Digest, string) digest.Source
}

// DefaultSetAllContent contains a correct but potentially slow implementation
// for SetAllContent that doesn't rely upon the implementation details of the
// particular cache store.
func DefaultSetAllContent(ctx context.Context, cs CacheStore, ds *digest.Store) (int, error) {
	ctx, span := trace.NewSpan(ctx, "SetAllContent")
	defer span.Close(nil)

	blobs := ds.List()
	span.SetAttr("blobs", len(blobs))

	n := 0
	for _, d := range blobs {
		if !cs.HasContent(ctx, d) {
			source, _ := ds.GetSource(d)
			if err := retry.Do(ctx, func() error {
				f, err := source.Open(ctx)
				if err != nil {
					return err
				}
				content, err := io.ReadAll(f)
				if err != nil {
					return err
				}
				err = cs.SetContent(ctx, d, source.String(), content)
				n += 1
				return err
			}); err != nil {
				return n, err
			}
		}
	}

	return n, nil
}
