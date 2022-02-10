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

package publicchromiumtests

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/gae/impl/memory"
)

func TestUpdateAndGet(t *testing.T) {
	// TODO(gregorynisbet): convert to test fixture
	ctx := context.Background()
	ctx = memory.Use(ctx)

	model := "xxx-model"
	buildTarget := "xxx-buildTarget"
	crosVersion := "xxx-cros-version"
	firmwareVersion := "xxx-firmware-version"
	faftVersion := "xxx-faft-version"

	Convey("StableVersion datastore", t, func() {
		Convey("Cros", func() {
			Convey("Cros not present initially", func() {
				item, err := GetTestName(ctx, buildTarget)
				So(err, ShouldNotBeNil)
				So(item, ShouldEqual, "")
			})
			// Convey("Cros write should succeed", func() {
			// 	err := PutPublicChromiumTestName(ctx, buildTarget, model)
			// 	So(err, ShouldBeNil)
			// })
			// Convey("Cros present after write", func() {
			// 	item, err := GetCrosStableVersion(ctx, buildTarget, model)
			// 	So(err, ShouldBeNil)
			// 	So(item, ShouldEqual, crosVersion)
			// })
			// Convey("Cros is not case-sensitive", func() {
			// 	err := PutSingleCrosStableVersion(ctx, "AAA", "model", crosVersion)
			// 	So(err, ShouldBeNil)
			// 	item, err := GetCrosStableVersion(ctx, "Aaa", "model")
			// 	So(err, ShouldBeNil)
			// 	So(item, ShouldEqual, crosVersion)
			// })
		})
	})
}

// func TestRemoveEmptyKeyOrValue(t *testing.T) {
// 	Convey("remove non-conforming keys and values", t, func() {
// 		ctx := context.Background()
// 		ctx = memory.Use(ctx)
// 		Convey("remove empty key good", func() {
// 			m := map[string]string{"": "a"}
// 			removeEmptyKeyOrValue(ctx, m)
// 			So(len(m), ShouldEqual, 0)
// 		})
// 		Convey("remove empty value good", func() {
// 			m := map[string]string{"a": ""}
// 			removeEmptyKeyOrValue(ctx, m)
// 			So(len(m), ShouldEqual, 0)
// 		})
// 		Convey("remove empty key and value good", func() {
// 			m := map[string]string{"": ""}
// 			removeEmptyKeyOrValue(ctx, m)
// 			So(len(m), ShouldEqual, 0)
// 		})
// 		Convey("remove conforming key and value bad", func() {
// 			m := map[string]string{"k": "v"}
// 			removeEmptyKeyOrValue(ctx, m)
// 			So(len(m), ShouldEqual, 1)
// 		})
// 	})
// }
