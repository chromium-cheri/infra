// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"context"
	"crypto/sha512"
	"fmt"
	"slices"

	"go.chromium.org/luci/common/logging"
)

// HashStringerSlice computes the SHA512 hash of a slice of stringers.
// Slices with identical items will generate the same hash
// regardless of the items' order.
func HashStringerSlice[T fmt.Stringer](elems ...T) [64]byte {
	var data []byte
	for _, elem := range elems {
		data = append(data, elem.String()...)
	}
	// Sort the data before hashing.
	// This ensures that the hash is consistent regardless of the order
	// of the elements in the slice.
	slices.Sort(data)
	return sha512.Sum512(data)
}

// IsCacheStale checks if the cache entry is stale.
// Only elements with a string representation can be passed to IsCacheStale.
// If the cache is considered stale,
// the entry is updated and the function returns true.
func IsCacheStale[T fmt.Stringer](ctx context.Context, key string, current ...T) bool {
	simpleCache := FromContext[string, [64]byte](ctx)
	if simpleCache == nil {
		// Cache should always be present in context.
		// We never recreate a new cache instance.
		// Therefore, if this path is reached once it will always be
		// reached for the full life of the service.
		// The service can run without a cache instance no need to error out.
		logging.Errorf(ctx, "failed to extract cache from context")
		return true
	}
	// The Get method checks for entry expiration.
	cached, ok := simpleCache.Get(key)
	if !ok {
		// Most likely first time encountering this key or the entry expired.
		logging.Infof(ctx, "failed to get cached data for key %s; updating cache entry", key)
		simpleCache.Set(key, HashStringerSlice(current...))
		return true
	}
	hash := HashStringerSlice(current...)
	if hash == cached {
		logging.Infof(ctx, "cached and current data for key: %s are the same", key)
		return false
	}
	logging.Infof(ctx, "cached and current data for key: %s are different; updating cache entry", key)
	simpleCache.Set(key, hash)
	return true
}
