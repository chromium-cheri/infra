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

// SetDefault(fn) is the equivalent of sync.Pool.New = fn
// Unfortunately it's impossible to provide our own `pool.New = fn` without some kind of constructor.
func (p *Pool[T]) SetDefault(fn func() *T) {
	p.p.New = func() any {
	    return fn()
	}
}

// Put is the equivalent of sync.Pool.Put
func (p *Pool[T]) Put(value *T) {
	p.p.Put(value)
}

// Get is the equivalent of sync.Pool.Get
func (p *Pool[T]) Get() *T {
	return p.p.Get().(*T)
}