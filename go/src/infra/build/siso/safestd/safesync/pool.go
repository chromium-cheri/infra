// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package safesync

import "sync"

// Pool is a type-safe wrapper of sync.Pool
// It only allows pointers, since storing non-pointer values almost universally
// a bad idea (https://staticcheck.dev/docs/checks#SA6002)
type Pool[T any] struct {
	p sync.Pool
}

// SetDefault(fn) replaces `pool.New = fn
func (p *Pool[T]) SetDefault(fn func() *T) {
	p.p.New = func() any {
	    return fn()
	}
}

// Put puts a new entry into the pool.
func (p *Pool[T]) Put(value *T) {
	p.p.Put(value)
}

// Get retrieves an existing entry from the pool, or calls the default function set by SetDefault.
func (p *Pool[T]) Get() *T {
	return p.p.Get().(*T)
}