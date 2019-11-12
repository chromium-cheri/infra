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

package stableversion

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/impl/memory"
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

	model2 := "xxx-model-2"
	buildTarget2 := "xxx-buildTarget-2"
	crosVersion2 := "xxx-cros-version-2"
	firmwareVersion2 := "xxx-firmware-version-2"
	faftVersion2 := "xxx-faft-version-2"

	Convey("StableVersion datastore", t, func() {
		Convey("Cros", func() {
			Convey("Cros not present initially", func() {
				item, err := GetCrosStableVersion(ctx, buildTarget)
				So(err, ShouldNotBeNil)
				So(item, ShouldEqual, "")
			})
			Convey("Cros write should succeed", func() {
				err := PutSingleCrosStableVersion(ctx, buildTarget, crosVersion)
				So(err, ShouldBeNil)
			})
			Convey("Cros present after write", func() {
				item, err := GetCrosStableVersion(ctx, buildTarget)
				So(err, ShouldBeNil)
				So(item, ShouldEqual, crosVersion)
			})
		})
		Convey("Cros-Put", func() {
			Convey("Cros not present initially", func() {
				item, err := GetCrosStableVersion(ctx, buildTarget2)
				So(err, ShouldNotBeNil)
				So(item, ShouldEqual, "")
			})
			Convey("Cros write non-trivial model should fail", func() {
				err := PutStableVersion(ctx, "cros", buildTarget2, "nontrivial model", crosVersion2)
				So(err, ShouldNotBeNil)
			})
			Convey("Cros write should succeed", func() {
				err := PutStableVersion(ctx, "cros", buildTarget2, "", crosVersion2)
				So(err, ShouldBeNil)
			})
			Convey("Cros present after write", func() {
				item, err := GetCrosStableVersion(ctx, buildTarget2)
				So(err, ShouldBeNil)
				So(item, ShouldEqual, crosVersion2)
			})
		})
		Convey("Faft", func() {
			Convey("Faft not present initially", func() {
				item, err := GetFaftStableVersion(ctx, buildTarget, model)
				So(err, ShouldNotBeNil)
				So(item, ShouldEqual, "")
			})
			Convey("Faft write should succeed", func() {
				err := PutSingleFaftStableVersion(ctx, buildTarget, model, faftVersion)
				So(err, ShouldBeNil)
			})
			Convey("Faft present after write", func() {
				item, err := GetFaftStableVersion(ctx, buildTarget, model)
				So(err, ShouldBeNil)
				So(item, ShouldEqual, faftVersion)
			})
		})
		Convey("Faft-Put", func() {
			Convey("Faft not present initially", func() {
				item, err := GetFaftStableVersion(ctx, buildTarget2, model2)
				So(err, ShouldNotBeNil)
				So(item, ShouldEqual, "")
			})
			Convey("Faft write should succeed", func() {
				err := PutStableVersion(ctx, "faft", buildTarget2, model2, faftVersion2)
				So(err, ShouldBeNil)
			})
			Convey("Faft present after write", func() {
				item, err := GetFaftStableVersion(ctx, buildTarget2, model2)
				So(err, ShouldBeNil)
				So(item, ShouldEqual, faftVersion2)
			})
		})
		Convey("Firmware", func() {
			Convey("Firmware not present initially", func() {
				item, err := GetFirmwareStableVersion(ctx, buildTarget, model)
				So(err, ShouldNotBeNil)
				So(item, ShouldEqual, "")
			})
			Convey("Firmware write should succeed", func() {
				err := PutSingleFirmwareStableVersion(ctx, buildTarget, model, firmwareVersion)
				So(err, ShouldBeNil)
			})
			Convey("Firmware present after write", func() {
				item, err := GetFirmwareStableVersion(ctx, buildTarget, model)
				So(err, ShouldBeNil)
				So(item, ShouldEqual, firmwareVersion)
			})
		})
		Convey("Firmware-Put", func() {
			Convey("Firmware not present initially", func() {
				item, err := GetFirmwareStableVersion(ctx, buildTarget2, model2)
				So(err, ShouldNotBeNil)
				So(item, ShouldEqual, "")
			})
			Convey("Firmware write should succeed", func() {
				err := PutStableVersion(ctx, "firmware", buildTarget2, model2, firmwareVersion2)
				So(err, ShouldBeNil)
			})
			Convey("Firmware present after write", func() {
				item, err := GetFirmwareStableVersion(ctx, buildTarget2, model2)
				So(err, ShouldBeNil)
				So(item, ShouldEqual, firmwareVersion2)
			})
		})
		Convey("Put nonexistent kind", func() {
			Convey("nonexistent kind should fail", func() {
				err := PutStableVersion(ctx, "nonexistent kind", buildTarget2, model2, firmwareVersion2)
				So(err, ShouldNotBeNil)
			})
			Convey("emptry kind should fail", func() {
				err := PutStableVersion(ctx, "", buildTarget2, model2, firmwareVersion2)
				So(err, ShouldNotBeNil)
			})
		})
	})
}

func TestMakeStableVersionEntity(t *testing.T) {
	Convey("MakeStableVersionEntity", t, func() {
		Convey("Empty map bad", func() {
			_, err := MakeStableVersionEntity(map[string]string{})
			So(err, ShouldNotBeNil)
		})
		Convey("cros map good", func() {
			e, err := MakeStableVersionEntity(map[string]string{
				"kind":        "cros",
				"buildTarget": "a",
				"version":     "v",
			})
			So(err, ShouldBeNil)
			e2, ok := e.(*crosStableVersionEntity)
			So(ok, ShouldEqual, true)
			So(e2.ID, ShouldEqual, "a")
			So(e2.Cros, ShouldEqual, "v")
		})
		Convey("faft map good", func() {
			e, err := MakeStableVersionEntity(map[string]string{
				"kind":        "faft",
				"buildTarget": "a",
				"model":       "m",
				"version":     "v",
			})
			So(err, ShouldBeNil)
			e2, ok := e.(*faftStableVersionEntity)
			So(ok, ShouldEqual, true)
			So(e2.ID, ShouldEqual, "a;m")
			So(e2.Faft, ShouldEqual, "v")
		})
		Convey("firmware map good", func() {
			e, err := MakeStableVersionEntity(map[string]string{
				"kind":        "firmware",
				"buildTarget": "a",
				"model":       "m",
				"version":     "v",
			})
			So(err, ShouldBeNil)
			e2, ok := e.(*firmwareStableVersionEntity)
			So(ok, ShouldEqual, true)
			So(e2.ID, ShouldEqual, "a;m")
			So(e2.Firmware, ShouldEqual, "v")
		})
	})
}

func TestJoinBuildTargetModel(t *testing.T) {
	Convey("test joining buildTarget and model", t, func() {
		Convey("non-empty strings good", func() {
			s, err := JoinBuildTargetModel("a", "m")
			So(s, ShouldEqual, "a;m")
			So(err, ShouldBeNil)
		})
		Convey("empty string bad", func() {
			s, err := JoinBuildTargetModel("", "m")
			So(s, ShouldEqual, "")
			So(err, ShouldNotBeNil)
		})
	})
}
