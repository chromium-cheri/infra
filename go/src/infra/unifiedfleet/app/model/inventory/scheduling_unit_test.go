// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"fmt"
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

func TestDeleteSchedulingUnit(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	su1 := mockSchedulingUnit("su-1")
	CreateSchedulingUnit(ctx, su1)
	Convey("DeleteSchedulingUnit", t, func() {
		Convey("Delete SchedulingUnit successfully by existing ID", func() {
			err := DeleteSchedulingUnit(ctx, "su-1")
			So(err, ShouldBeNil)

			resp, err := GetSchedulingUnit(ctx, "su-1")
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, NotFound)
		})
		Convey("Delete SchedulingUnit by non-existing ID", func() {
			err := DeleteSchedulingUnit(ctx, "su-5")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, NotFound)
		})
		Convey("Delete SchedulingUnit - invalid ID", func() {
			err := DeleteSchedulingUnit(ctx, "")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, InternalError)
		})
	})
}

func TestListSchedulingUnits(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	SchedulingUnits := make([]*ufspb.SchedulingUnit, 0, 4)
	for i := 0; i < 4; i++ {
		su := mockSchedulingUnit(fmt.Sprintf("su-%d", i))
		resp, _ := CreateSchedulingUnit(ctx, su)
		SchedulingUnits = append(SchedulingUnits, resp)
	}
	Convey("ListSchedulingUnits", t, func() {
		Convey("List SchedulingUnits - page_token invalid", func() {
			resp, nextPageToken, err := ListSchedulingUnits(ctx, 5, "abc", nil, false)
			So(resp, ShouldBeNil)
			So(nextPageToken, ShouldBeEmpty)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, InvalidPageToken)
		})

		Convey("List SchedulingUnits - Full listing with no pagination", func() {
			resp, nextPageToken, err := ListSchedulingUnits(ctx, 4, "", nil, false)
			So(resp, ShouldNotBeNil)
			So(nextPageToken, ShouldNotBeEmpty)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, SchedulingUnits)
		})

		Convey("List SchedulingUnits - listing with pagination", func() {
			resp, nextPageToken, err := ListSchedulingUnits(ctx, 3, "", nil, false)
			So(resp, ShouldNotBeNil)
			So(nextPageToken, ShouldNotBeEmpty)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, SchedulingUnits[:3])

			resp, _, err = ListSchedulingUnits(ctx, 2, nextPageToken, nil, false)
			So(resp, ShouldNotBeNil)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, SchedulingUnits[3:])
		})
	})
}
