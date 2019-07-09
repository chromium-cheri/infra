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

	"go.chromium.org/luci/common/data/stringset"
)

type Set struct {
	sortedItems sort.StringSlice
}

func NewFromSlice(vals ...string) *Set {
	deduped := stringset.NewFromSlice(vals...)

	s := &Set{
		sortedItems: deduped.ToSlice(),
	}
	
	s.sortedItems.Sort()
	return s
}

func (s *Set) Has(value string) bool {
	i := sort.SearchStrings(s.sortedItems, value)
	return i < len(s.sortedItems) && s.sortedItems[i] == value
}

func (s *Set) Contains(other stringset.Iterable) bool {
	contains := true
	other.Iter(func(v string) bool {
		if !s.Has(v) {
			contains = false
			return false
		}
		return true
	})
	return contains
}

func (s *Set) Len() int {
	return len(s.sortedItems)
}

func (s *Set) Iter(f func(string) bool) {
	for _, v := range s.sortedItems {
		if !f(v) {
			return
		}
	}
}

func (s *Set) ToSlice() []string {
	return s.sortedItems
}
