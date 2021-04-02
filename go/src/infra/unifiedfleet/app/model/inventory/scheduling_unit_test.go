// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/appengine/gaetesting"
	. "go.chromium.org/luci/common/testing/assertions"
	"go.chromium.org/luci/gae/service/datastore"

	ufspb "infra/unifiedfleet/api/v1/models"
	. "infra/unifiedfleet/app/model/datastore"
)

func mockSchedulingUnit(name string) *ufspb.SchedulingUnit {
	return &ufspb.SchedulingUnit{
		Name: name,
	}
}

func TestCreateSchedulingUnit(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	Convey("CreateSchedulingUnit", t, func() {
		Convey("Create new SchedulingUnit", func() {
			su := mockSchedulingUnit("SU-X")
			resp, err := CreateSchedulingUnit(ctx, su)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, su)
		})
		Convey("Create existing SchedulingUnit", func() {
			su1 := mockSchedulingUnit("SU-Y")
			CreateSchedulingUnit(ctx, su1)

			resp, err := CreateSchedulingUnit(ctx, su1)
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, AlreadyExists)
		})
	})
}

func TestBatchCreateSchedulingUnits(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	Convey("BatchUpdateSchedulingUnits", t, func() {
		Convey("Create new SchedulingUnit", func() {
			su := mockSchedulingUnit("SU-A")
			resp, err := BatchUpdateSchedulingUnits(ctx, []*ufspb.SchedulingUnit{su})
			So(err, ShouldBeNil)
			So(resp[0], ShouldResembleProto, su)
		})
	})
}

func TestGetSchedulingUnit(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	su1 := mockSchedulingUnit("su-1")
	Convey("GetSchedulingUnit", t, func() {
		Convey("Get SchedulingUnit by existing name/ID", func() {
			resp, err := CreateSchedulingUnit(ctx, su1)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, su1)
			resp, err = GetSchedulingUnit(ctx, "su-1")
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, su1)
		})
		Convey("Get SchedulingUnit by non-existing name/ID", func() {
			resp, err := GetSchedulingUnit(ctx, "su-2")
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, NotFound)
		})
		Convey("Get SchedulingUnit - invalid name/ID", func() {
			resp, err := GetSchedulingUnit(ctx, "")
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, InternalError)
		})
	})
}
