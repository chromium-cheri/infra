// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

import (
	fleet "infra/libs/fleet/protos/go"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/appengine/gaetesting"
)

func mockChromeOSRack(id, lab, name string) *fleet.Rack {
	return &fleet.Rack{
		Id: &fleet.RackID{
			Value: id,
		},
		Location: &fleet.Location{
			Lab: lab,
		},
		Name: name,
		// [TODO](eshwarn) : Add new fields in the future
		Rack: &fleet.Rack_ChromeosRack{
			ChromeosRack: &fleet.ChromeOSRack{},
		},
	}
}

func mockChromeRack(id, lab, name string) *fleet.Rack {
	return &fleet.Rack{
		Id: &fleet.RackID{
			Value: id,
		},
		Location: &fleet.Location{
			Lab: lab,
		},
		Name: name,
		// [TODO](eshwarn) : Add new fields in the future
		Rack: &fleet.Rack_ChromeRack{
			ChromeRack: &fleet.ChromeRack{},
		},
	}
}

func assertRackEqual(a, b *fleet.Rack) {
	So(a.GetId().GetValue(), ShouldEqual, b.GetId().GetValue())
	So(a.GetLocation().GetLab(), ShouldEqual, b.GetLocation().GetLab())
	So(a.GetName(), ShouldEqual, b.GetName())
}

func getRackNames(racks []*fleet.Rack) []string {
	names := make([]string, len(racks))
	for i, p := range racks {
		names[i] = p.GetId().GetValue()
	}
	return names
}

func TestCreateRacks(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-1")
	chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
	Convey("CreateRacks", t, func() {
		Convey("Create 2 new Racks", func() {
			req := []*fleet.Rack{chromeOSRack1, chromeRack1}
			resp, err := CreateRacks(ctx, req)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, 2)
			So(resp.Failed(), ShouldHaveLength, 0)
			assertRackEqual(resp.Passed()[0].Data.(*fleet.Rack), chromeOSRack1)
			assertRackEqual(resp.Passed()[1].Data.(*fleet.Rack), chromeRack1)
		})
		Convey("Create existing Racks", func() {
			chromeRack2 := mockChromeRack("chrome-asset-2", "chromelab", "Rack-2")
			req := []*fleet.Rack{chromeOSRack1, chromeRack2}
			resp, err := CreateRacks(ctx, req)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, 1)
			So(resp.Failed(), ShouldHaveLength, 1)
			assertRackEqual(resp.Failed()[0].Data.(*fleet.Rack), chromeOSRack1)
			assertRackEqual(resp.Passed()[0].Data.(*fleet.Rack), chromeRack2)
		})
	})
}

func TestUpdateRacks(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-1")
	chromeOSRack2 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-2")
	chromeOSRack3 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-3")
	chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
	Convey("UpdateRacks", t, func() {
		Convey("Update existing Racks", func() {
			req := []*fleet.Rack{chromeOSRack1}
			resp, err := CreateRacks(ctx, req)
			So(err, ShouldBeNil)
			So(resp.Failed(), ShouldHaveLength, 0)
			So(resp.Passed(), ShouldHaveLength, 1)

			req = []*fleet.Rack{chromeOSRack2}
			resp, err = UpdateRacks(ctx, req)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, 1)
			So(resp.Failed(), ShouldHaveLength, 0)
			assertRackEqual(resp.Passed()[0].Data.(*fleet.Rack), chromeOSRack2)
		})
		Convey("Update non-existing Racks", func() {
			req := []*fleet.Rack{chromeRack1, chromeOSRack3}
			resp, err := UpdateRacks(ctx, req)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, 1)
			So(resp.Failed(), ShouldHaveLength, 1)
			assertRackEqual(resp.Passed()[0].Data.(*fleet.Rack), chromeOSRack3)
			assertRackEqual(resp.Failed()[0].Data.(*fleet.Rack), chromeRack1)
		})
	})
}

func TestGetRacksByID(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-1")
	chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
	chromeRack2 := mockChromeRack("chrome-asset-2", "chromelab", "Rack-2")
	Convey("GetRacksByID", t, func() {
		Convey("Get Racks by existing ID", func() {
			req := []*fleet.Rack{chromeOSRack1, chromeRack1}
			resp, err := CreateRacks(ctx, req)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, 2)
			So(resp.Failed(), ShouldHaveLength, 0)
			assertRackEqual(resp.Passed()[0].Data.(*fleet.Rack), chromeOSRack1)
			assertRackEqual(resp.Passed()[1].Data.(*fleet.Rack), chromeRack1)

			ids := []string{
				chromeOSRack1.GetId().GetValue(),
				chromeRack1.GetId().GetValue(),
			}
			resp = GetRacksByID(ctx, ids)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, 2)
			So(resp.Failed(), ShouldHaveLength, 0)
			assertRackEqual(resp.Passed()[0].Data.(*fleet.Rack), chromeOSRack1)
			assertRackEqual(resp.Passed()[1].Data.(*fleet.Rack), chromeRack1)
		})
		Convey("Get Racks by non-existing ID", func() {
			ids := []string{
				chromeRack2.GetId().GetValue(),
			}
			resp := GetRacksByID(ctx, ids)
			So(resp.Passed(), ShouldHaveLength, 0)
			So(resp.Failed(), ShouldHaveLength, 1)
			So(resp.Failed()[0].Err.Error(), ShouldContainSubstring, "datastore: no such entity")
		})
	})
}

func TestGetAllRacks(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	Convey("GetAllRacks", t, func() {
		Convey("Get empty Racks", func() {
			resp, err := GetAllRacks(ctx)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, 0)
			So(resp.Failed(), ShouldHaveLength, 0)
		})
		Convey("Get all the Racks", func() {
			chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "samus")
			chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
			input := []*fleet.Rack{chromeRack1, chromeOSRack1}
			resp, err := CreateRacks(ctx, input)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, 2)
			So(resp.Failed(), ShouldHaveLength, 0)
			assertRackEqual(resp.Passed()[0].Data.(*fleet.Rack), chromeRack1)
			assertRackEqual(resp.Passed()[1].Data.(*fleet.Rack), chromeOSRack1)

			resp, err = GetAllRacks(ctx)
			So(err, ShouldBeNil)
			So(resp.Passed(), ShouldHaveLength, 2)
			So(resp.Failed(), ShouldHaveLength, 0)
			output := []*fleet.Rack{
				resp.Passed()[0].Data.(*fleet.Rack),
				resp.Passed()[1].Data.(*fleet.Rack),
			}
			wants := getRackNames(input)
			gets := getRackNames(output)
			So(wants, ShouldResemble, gets)
		})
	})
}

func TestDeleteRacks(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	Convey("DeleteRacks", t, func() {
		chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rach-1")
		chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
		chromeRack2 := mockChromeRack("chrome-asset-2", "chromelab", "Rack-2")
		req := []*fleet.Rack{chromeOSRack1, chromeRack1}
		resp, err := CreateRacks(ctx, req)
		So(err, ShouldBeNil)
		So(resp.Passed(), ShouldHaveLength, 2)
		So(resp.Failed(), ShouldHaveLength, 0)
		assertRackEqual(resp.Passed()[0].Data.(*fleet.Rack), chromeOSRack1)
		assertRackEqual(resp.Passed()[1].Data.(*fleet.Rack), chromeRack1)

		Convey("Delete Racks by existing ID", func() {
			req := []string{
				chromeOSRack1.GetId().GetValue(),
				chromeRack1.GetId().GetValue(),
			}
			resp := DeleteRacks(ctx, req)
			So(resp.Passed(), ShouldHaveLength, 2)
			So(resp.Failed(), ShouldHaveLength, 0)
			So(resp.Passed()[0].Data.(*fleet.Rack).Id.GetValue(), ShouldEqual, "chromeos-asset-1")
			So(resp.Passed()[1].Data.(*fleet.Rack).Id.GetValue(), ShouldEqual, "chrome-asset-1")

			res, err := GetAllRacks(ctx)
			So(err, ShouldBeNil)
			So(res.Passed(), ShouldHaveLength, 0)
			So(res.Failed(), ShouldHaveLength, 0)
		})
		Convey("Delete Racks by non-existing ID", func() {
			req := []string{
				chromeRack2.GetId().GetValue(),
			}
			res := DeleteRacks(ctx, req)
			So(res.Passed(), ShouldHaveLength, 0)
			So(res.Failed(), ShouldHaveLength, 1)
			So(res.Failed()[0].Err.Error(), ShouldContainSubstring, "Entity not found")
		})
	})
}
