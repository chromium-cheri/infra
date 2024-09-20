// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

// arena is contiguous allocated memory to reduce allocations and impact to GC.
type arena[T any] struct {
	allocs []T
	next   int
}

func (a *arena[T]) reserve(n int) {
	a.allocs = make([]T, n)
}

func (a *arena[T]) new() *T {
	p := &a.allocs[a.next]
	a.next++
	return p
}

func (a *arena[T]) chunk(n int) arena[T] {
	s := a.allocs[a.next : a.next+n]
	a.next += n
	return arena[T]{
		allocs: s,
	}
}

func (a *arena[T]) slice(n int) []T {
	s := a.allocs[a.next : a.next+n]
	a.next += n
	return s
}

func (a *arena[T]) len() int {
	return a.next
}

func (a *arena[T]) used() []T {
	return a.allocs[:a.next]
}

func (a *arena[T]) at(i int) *T {
	return &a.allocs[i]
}
