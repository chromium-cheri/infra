// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cache defines a simple in-memory cache.
// luci/common offers a caching package
// but it is not suitable for our use case.
package cache

import (
	"context"
	"time"
)

type contextKey string

// cacheKey is the key used to store the cache in the context.
const cacheKey contextKey = "cache"

// cacheEntry is a single entry in the cache.
type cacheEntry[V any] struct {
	// data is the actual data stored in the cache.
	data V
	// expiration is the time when the data will expire.
	expiration time.Time
}

// cache is a simple in-memory cache.
type cache[K comparable, V any] struct {
	// TTL is the time to live of the cache.
	// This is global to all cache entries.
	TTL time.Duration
	// entries is the actual cache entries.
	entries map[K]*cacheEntry[V]
}

// NewCache creates a new cache with the given TTL time.
func NewCache[K comparable, V any](ttl time.Duration) *cache[K, V] {
	return &cache[K, V]{
		TTL:     ttl,
		entries: make(map[K]*cacheEntry[V]),
	}
}

// Get returns the value associated with the given key.
// If the key is not found or the value is expired,
// the function returns the zero value of V and false.
func (c *cache[K, V]) Get(key K) (V, bool) {
	// Zero value of V.
	var out V
	entry, ok := c.entries[key]
	if !ok {
		return out, false
	}
	if c.IsExpired(key) {
		delete(c.entries, key)
		return out, false
	}
	return entry.data, true
}

func (c *cache[K, V]) Set(key K, value V) {
	c.entries[key] = &cacheEntry[V]{
		data:       value,
		expiration: time.Now().Add(c.TTL),
	}
}

func (c *cache[K, V]) Delete(key K) {
	delete(c.entries, key)
}

func (c *cache[K, V]) Size() int {
	return len(c.entries)
}

func (c *cache[K, V]) Clear() {
	c.entries = make(map[K]*cacheEntry[V])
}

// IsExpired returns true if the value associated with the given key is expired.
func (c *cache[K, V]) IsExpired(key K) bool {
	entry, ok := c.entries[key]
	if !ok {
		return true
	}
	return time.Now().After(entry.expiration)
}

// WithCache returns a new context with the given cache.
func WithCache[K comparable, V any](ctx context.Context, cache *cache[K, V]) context.Context {
	return context.WithValue(ctx, cacheKey, cache)
}

// FromContext returns the cache associated with the given context.
// If the context does not contain a cache, the function returns nil.
func FromContext[K comparable, V any](ctx context.Context) (*cache[K, V], bool) {
	cache, ok := ctx.Value(cacheKey).(*cache[K, V])
	return cache, ok
}
