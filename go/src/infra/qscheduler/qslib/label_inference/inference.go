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

package inference

import (
	"go.chromium.org/luci/common/data/stringset"
)

func ImpliedLabels(labelSets []stringset.Set) map[string]stringset.Set{
	implied := make(map[string]stringset.Set)
	for _, set := range labelSets {
		set.Iter(func(label string) bool {
			impliedForLabel, ok := implied[label]
			if !ok {
				implied[label] = stringset.NewFromSlice(set.ToSlice()...)
				implied[label].Del(label)
				return true
			}
			implied[label] = impliedForLabel.Intersect(set)
			return true
		})
	}
	return implied
}