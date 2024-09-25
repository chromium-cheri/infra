// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

type slab[T any] struct {
	allocs []T
	next   int
}

func newSlab[T any](n int) slab[T] {
	return slab[T]{
		allocs: make([]T, n),
	}
}

func (s *slab[T]) new() *T {
	if s.next >= len(s.allocs) {
		s.allocs = make([]T, len(s.allocs))
		s.next = 0
	}
	p := &s.allocs[s.next]
	s.next++
	return p
}

func (s *slab[T]) unnew() {
	if s.next <= 0 {
		return
	}
	s.next--
}

func (s *slab[T]) slice(n int) []T {
	if n >= len(s.allocs)/2 {
		return make([]T, n)
	}
	if s.next+n >= len(s.allocs) {
		return make([]T, n)
	}
	r := s.allocs[s.next : s.next+n : s.next+n]
	s.next += n
	return r
}
