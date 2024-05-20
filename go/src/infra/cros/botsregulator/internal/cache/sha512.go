// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"context"
	"crypto/sha512"
	"fmt"

	"go.chromium.org/luci/common/logging"
)

// migrationKey is the key used to cache the config file hash.
const migrationKey = "migration"

// HashStringer returns the SHA-512 hash of the given stringer.
func HashStringer(elem fmt.Stringer) [64]byte {
	return sha512.Sum512([]byte(elem.String()))
}

// IsCacheStale checks if the cache entry is stale.
// Only elements with a string representation can be passed to IsCacheStale.
// If the cache is considered stale,
// the entry is updated and the function returns true.
func IsCacheStale(ctx context.Context, current fmt.Stringer) bool {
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
	// Get checks for entry expiration.
	cached, ok := simpleCache.Get(migrationKey)
	if !ok {
		// Most likely first time encountering this key or the entry expired.
		logging.Infof(ctx, "failed to get cached data for key %s; updating cache entry", migrationKey)
		simpleCache.Set("migration", HashStringer(current))
		return true
	}
	hash := HashStringer(current)
	if hash == cached {
		logging.Infof(ctx, "cached and current data for key: %s are the same", migrationKey)
		return false
	}
	logging.Infof(ctx, "cached and current data for key: %s are different; updating cache entry", migrationKey)
	simpleCache.Set("migration", HashStringer(current))
	return true
}
