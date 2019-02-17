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
	"testing"

	"go.chromium.org/luci/common/data/stringset"

	. "github.com/smartystreets/goconvey/convey"
)

func TestImpliedLabels(t *testing.T) {
	Convey("Given a set of labelSets", t, func() {
		labelSets := []stringset.Set{
			stringset.NewFromSlice("a"),
			stringset.NewFromSlice("a", "b"),
			stringset.NewFromSlice("a", "b", "c"),
			stringset.NewFromSlice("a", "d"),
		}
		implied := ImpliedLabels(labelSets)
		So(implied["a"], ShouldBeEmpty)
		So(implied["b"], ShouldHaveLength, 1)
		So(implied["b"], ShouldContainKey, "a")
		So(implied["c"], ShouldHaveLength, 2)
		So(implied["c"], ShouldContainKey, "a")
		So(implied["c"], ShouldContainKey, "b")
		So(implied["d"], ShouldHaveLength, 1)
		So(implied["d"], ShouldContainKey, "a")
	})
}