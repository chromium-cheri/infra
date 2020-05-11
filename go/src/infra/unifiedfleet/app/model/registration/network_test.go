// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/appengine/gaetesting"
	. "go.chromium.org/luci/common/testing/assertions"

	proto "infra/unifiedfleet/api/v1/proto"
)

func TestBatchUpdateNics(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	Convey("batch update nics", t, func() {
		nics := []*proto.Nic{
			mockNic("nic1", "mac1"),
			mockNic("nic2", "mac2"),
		}
		Convey("happy path", func() {
			resp, err := BatchUpdateNics(ctx, nics)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, nics)
			getRes, err := GetNics(ctx, "", "", false)
			So(err, ShouldBeNil)
			So(getRes, ShouldResembleProto, nics)
		})
		Convey("happy path also for adding existing nics", func() {
			nics2 := []*proto.Nic{
				mockNic("nic1", "mac1-1"),
			}
			resp, err := BatchUpdateNics(ctx, nics2)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, nics2)
			nics, err := GetNicsByID(ctx, []string{"nic1"})
			So(err, ShouldBeNil)
			So(nics[0].GetMacAddress(), ShouldEqual, "mac1-1")
		})
	})
}

func TestImportNics(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	Convey("import nics", t, func() {
		nics := []*proto.Nic{
			mockNic("nic1", "mac1"),
			mockNic("nic2", "mac2"),
		}
		Convey("happy path", func() {
			resp, err := ImportNics(ctx, nics)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, len(nics))
			getRes, err := GetNics(ctx, "", "", false)
			So(err, ShouldBeNil)
			So(getRes, ShouldResembleProto, nics)
		})
		Convey("happy path also for importing existing nics", func() {
			nics2 := []*proto.Nic{
				mockNic("nic1", "mac1-1"),
			}
			resp, err := ImportNics(ctx, nics2)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, len(nics2))
			nics, err := GetNicsByID(ctx, []string{"nic1"})
			So(err, ShouldBeNil)
			fmt.Println("returned nics:", nics)
			So(nics[0].GetMacAddress(), ShouldEqual, "mac1-1")
		})
	})
}

func mockNic(id, macAddress string) *proto.Nic {
	return &proto.Nic{
		Name:       id,
		MacAddress: macAddress,
	}
}
