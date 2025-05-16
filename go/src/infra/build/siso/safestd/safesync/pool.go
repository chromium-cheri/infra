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

func NewPool[T any](fn func() *T) Pool[T] {
	return Pool[T]{
		p: sync.Pool{
			New: func() any {
				return fn()
			},
		},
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