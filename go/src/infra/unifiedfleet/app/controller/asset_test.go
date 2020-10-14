// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/history"
	"infra/unifiedfleet/app/model/registration"
	"infra/unifiedfleet/app/util"
)

func mockRack(name, row string, zone ufspb.Zone) *ufspb.Rack {
	return &ufspb.Rack{
		Name: name,
		Location: &ufspb.Location{
			Zone:        zone,
			Row:         row,
			BarcodeName: name,
		},
	}
}

func mockAsset(name, model, row, rack, pos, host string, aType ufspb.AssetType, zone ufspb.Zone) *ufspb.Asset {
	return &ufspb.Asset{
		Name:  name,
		Type:  aType,
		Model: model,
		Location: &ufspb.Location{
			Zone:        zone,
			Row:         row,
			Rack:        rack,
			Position:    pos,
			BarcodeName: host,
		},
	}
}

func mockAssetInfo(serialNumber, costCenter, googleCodeName, model, buildTarget, referenceBoard, ethernetMacAddress, sku, phase string) *ufspb.AssetInfo {
	return &ufspb.AssetInfo{
		SerialNumber:       serialNumber,
		CostCenter:         costCenter,
		GoogleCodeName:     googleCodeName,
		Model:              model,
		BuildTarget:        buildTarget,
		ReferenceBoard:     referenceBoard,
		EthernetMacAddress: ethernetMacAddress,
		Sku:                sku,
		Phase:              phase,
	}
}

func TestAssetRegistration(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	Convey("Testing AssetRegistration", t, func() {
		Convey("Register machine with existing rack", func() {
			r := mockRack("chromeos6-row2-rack3", "2", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, r)
			So(err, ShouldBeNil)
			a := mockAsset("C001001", "eve", "2", "chromeos6-row2-rack3", "1", "chromeos6-row2-rack3-host1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = AssetRegistration(ctx, a)
			So(err, ShouldBeNil)
			changes, err := history.QueryChangesByPropertyName(ctx, "name", "assets/C001001")
			So(err, ShouldBeNil)
			So(changes, ShouldHaveLength, 1)
			So(changes[0].GetEventLabel(), ShouldEqual, "asset")
			So(changes[0].GetOldValue(), ShouldEqual, LifeCycleRegistration)
			So(changes[0].GetNewValue(), ShouldEqual, LifeCycleRegistration)
		})
		Convey("Register machine with non-existent rack", func() {
			a := mockAsset("C001002", "eve", "2", "chromeos6-row3-rack3", "1", "chromeos6-row2-rack3-host1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err := AssetRegistration(ctx, a)
			So(err, ShouldNotBeNil)
			changes, err := history.QueryChangesByPropertyName(ctx, "name", "assets/C001002")
			So(err, ShouldBeNil)
			So(changes, ShouldHaveLength, 0)
		})
		Convey("Register machine with invalid name", func() {
			r := mockRack("chromeos6-row4-rack3", "2", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, r)
			So(err, ShouldBeNil)
			a := mockAsset("", "eve", "4", "chromeos6-row4-rack3", "1", "chromeos6-row4-rack3-host1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = AssetRegistration(ctx, a)
			So(err, ShouldNotBeNil)
		})
	})
}

func TestUpdateAsset(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	Convey("Testing UpdateAsset", t, func() {
		Convey("Update non existent asset", func() {
			r := mockRack("chromeos6-row2-rack3", "2", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, r)
			So(err, ShouldBeNil)
			b := mockAsset("C001001", "eve", "2", "chromeos6-row2-rack3", "1", "chromeos6-row2-rack3-host1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = UpdateAsset(ctx, b)
			So(err.Error(), ShouldContainSubstring, "Entity not found")
			changes, err := history.QueryChangesByPropertyName(ctx, "name", "assets/C001001")
			So(err, ShouldBeNil)
			So(changes, ShouldHaveLength, 0)
		})

		Convey("Move asset to non-existent rack", func() {
			a := mockAsset("C001001", "eve", "2", "chromeos6-row2-rack3", "1", "chromeos6-row2-rack3-host1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err := AssetRegistration(ctx, a)
			So(err, ShouldBeNil)
			b := mockAsset("C001001", "eve", "2", "chromeos6-row2-rack4", "1", "chromeos6-row2-rack3-host1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = UpdateAsset(ctx, b)
			So(err.Error(), ShouldContainSubstring, "There is no Rack with RackID chromeos6-row2-rack4")
			changes, err := history.QueryChangesByPropertyName(ctx, "name", "assets/C001001")
			So(err, ShouldBeNil)
			So(changes, ShouldHaveLength, 0)
		})

		Convey("Move Asset to existing rack", func() {
			r := mockRack("chromeos6-row2-rack5", "2", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, r)
			So(err, ShouldBeNil)
			r = mockRack("chromeos6-row2-rack6", "2", ufspb.Zone_ZONE_CHROMEOS6)
			_, err = registration.CreateRack(ctx, r)
			So(err, ShouldBeNil)
			a := mockAsset("C001002", "eve", "2", "chromeos6-row2-rack5", "1", "chromeos6-row2-rack3-host1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = AssetRegistration(ctx, a)
			So(err, ShouldBeNil)
			b := mockAsset("C001002", "eve", "2", "chromeos6-row2-rack6", "2", "chromeos6-row2-rack4-host2", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = UpdateAsset(ctx, b)
			So(err, ShouldBeNil)
			changes, err := history.QueryChangesByPropertyName(ctx, "name", "assets/C001002")
			So(err, ShouldBeNil)
			So(changes, ShouldHaveLength, 1)
		})

		Convey("Update Asset info of an asset", func() {
			r := mockRack("chromeos6-row2-rack7", "2", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, r)
			So(err, ShouldBeNil)
			a := mockAsset("C001003", "eve", "2", "chromeos6-row2-rack5", "3", "chromeos6-row2-rack3-host1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = AssetRegistration(ctx, a)
			So(err, ShouldBeNil)
			ai := mockAssetInfo("MTV100212", "", "", "", "", "", "", "", "")
			a.Info = ai
			_, err = UpdateAsset(ctx, a)
			So(err, ShouldBeNil)
			changes, err := history.QueryChangesByPropertyName(ctx, "name", "assets/C001003")
			So(err, ShouldBeNil)
			So(changes, ShouldHaveLength, 1)
			So(changes[0].GetEventLabel(), ShouldEqual, "asset.info.serial_number")
			So(changes[0].GetOldValue(), ShouldEqual, "")
			So(changes[0].GetNewValue(), ShouldEqual, "MTV100212")
		})
	})
}

func TestGetAsset(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	Convey("Testing GetAsset", t, func() {
		Convey("Get existing assets", func() {
			r := mockRack("chromeos6-row2-rack3", "2", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := RackRegistration(ctx, r)
			So(err, ShouldBeNil)
			a := mockAsset("C001001", "eve", "2", "chromeos6-row2-rack3", "1", "chromeos6-row2-rack3-host1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = AssetRegistration(ctx, a)
			So(err, ShouldBeNil)
			respA, err := GetAsset(ctx, "C001001")
			So(err, ShouldBeNil)
			So(respA, ShouldResembleProto, a)
		})
		Convey("Get non existing assets", func() {
			respA, err := GetAsset(ctx, "C001004")
			So(err, ShouldNotBeNil)
			So(respA, ShouldBeNil)
		})
		Convey("Get invalid assets", func() {
			respB, err := GetAsset(ctx, "")
			So(err, ShouldNotBeNil)
			So(respB, ShouldBeNil)
		})
	})
}

func createArrayOfMockAssets(n int, prefix, zone, assetType, model string) []*ufspb.Asset {
	var assets []*ufspb.Asset
	for i := 0; i < n; i++ {
		aType := ufspb.AssetType_UNDEFINED
		if assetType == "DUT" {
			aType = ufspb.AssetType_DUT
		} else if assetType == "LABSTATION" {
			aType = ufspb.AssetType_LABSTATION
		}
		a := mockAsset(fmt.Sprintf("%s00%d", prefix, i), model, "2", fmt.Sprintf("%s-row2-rack3", zone), fmt.Sprintf("%d", i), fmt.Sprintf("%s-row2-rack3-host%d", zone, i), aType, util.ToUFSZone(zone))
		assets = append(assets, a)
	}
	return assets
}

func TestListAssets(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	Convey("Testing ListAssets", t, func() {
		Convey("List assets from empty database", func() {
			respAssets, _, err := ListAssets(ctx, 10, "", "", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 0)
		})
		Convey("List all existing assets", func() {
			r := mockRack("chromeos6-row2-rack3", "2", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := RackRegistration(ctx, r)
			So(err, ShouldBeNil)
			r = mockRack("chromeos2-row2-rack3", "2", ufspb.Zone_ZONE_CHROMEOS2)
			_, err = RackRegistration(ctx, r)
			So(err, ShouldBeNil)
			duts := createArrayOfMockAssets(4, "C001", "chromeos6", "DUT", "eve")
			labstations := createArrayOfMockAssets(4, "C002", "chromeos2", "LABSTATION", "guado")
			assets := append(duts, labstations...)
			for _, asset := range assets {
				_, err := AssetRegistration(ctx, asset)
				So(err, ShouldBeNil)
			}
			respAssets, _, err := ListAssets(ctx, 10, "", "", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 8)
		})
		Convey("List assets by zone", func() {
			respAssets, _, err := ListAssets(ctx, 10, "", "zone=chromeos2", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 4)
			respAssets, _, err = ListAssets(ctx, 10, "", "zone=chromeos6", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 4)
		})
		Convey("List assets by model", func() {
			respAssets, _, err := ListAssets(ctx, 10, "", "model=guado", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 4)
			respAssets, _, err = ListAssets(ctx, 10, "", "model=eve", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 4)
		})
		Convey("List assets by type", func() {
			respAssets, _, err := ListAssets(ctx, 10, "", "type=DUT", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 4)
			respAssets, _, err = ListAssets(ctx, 10, "", "type=LABSTATION", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 4)
			fmt.Println(respAssets)
		})
		Convey("List assets by combination of filters", func() {
			respAssets, _, err := ListAssets(ctx, 10, "", "type=DUT&model=eve", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 4)
			respAssets, _, err = ListAssets(ctx, 10, "", "type=LABSTATION&zone=chromeos2", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 4)
			respAssets, _, err = ListAssets(ctx, 10, "", "type=LABSTATION&zone=chromeos2&model=guado", false)
			So(err, ShouldBeNil)
			So(respAssets, ShouldHaveLength, 4)
		})
	})
}
