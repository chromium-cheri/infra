// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package allocators

import (
	"sync"
)

// ReusableSlice allocates slices without having to call grow.
// It simply reuses slices that have been freed.
type ReusableSlice[T any] struct {
	pool sync.Pool
}

// Init creates a pool of slices, with each slice having an initial capacity of defaultCapacity.
func (r *ReusableSlice[T]) Init(defaultCapacity int) {
	r.pool.New = func() any {
		slice := make([]T, 0, defaultCapacity)
		return &slice
	}
}

// Alloc returns a previously freed slice if able, and if not, returns a slice of length defaultCapacity.
// It will return a slice with 0 length and arbitrary capacity.
func (r *ReusableSlice[T]) Alloc() *[]T {
	return r.pool.Get().(*[]T)
}

// Free returns a slice it to the pool for future use.
func (r *ReusableSlice[T]) Free(slice *[]T) {
	*slice = (*slice)[:0]
	r.pool.Put(slice)
}

// FreeUnused returns the unused parts of the slice back to the pool.
func (r *ReusableSlice[T]) FreeUnused(slice *[]T) []T {
	nUsed := len(*slice)
	used := (*slice)[0:nUsed:nUsed]
	*slice = (*slice)[nUsed:nUsed]
	r.pool.Put(slice)
	return used
}

// Cleanup frees all memory previously allocated.
func (r *ReusableSlice[T]) Cleanup() {
	r.pool = sync.Pool{}
}
