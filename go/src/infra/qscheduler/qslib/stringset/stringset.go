// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package stringset provides an interface similar to
// "go.chromium.org/luci/common/data/stringset", but optimized
// for fast Contains performance on small sets.
package stringset

import (
	"sort"
)

type Set struct {
	sortedItems sort.StringSlice
}

func New(sizeHint int) *Set {
	return &Set{
		sortedItems: make([]string, 0, sizeHint),
	}
}

func NewFromSlice(vals ...string) *Set {
	s := &Set{
		sortedItems: make([]string, 0, len(vals)),
	}
	copy(vals, s.sortedItems)
	s.sortedItems.Sort()
	return s
}

func (s *Set) Has(value string) bool {
	i := sort.SearchStrings(s.sortedItems, value)
	return i < len(s.sortedItems) && s.sortedItems[i] == value
}

func (s *Set) Contains(other Set) bool {
	for _, v := range other.sortedItems {
		if !s.Has(v) {
			return false
		}
	}
	return true
}
