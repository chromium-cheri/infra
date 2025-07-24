// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"testing"

	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/proto"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	. "go.chromium.org/infra/unifiedfleet/app/model/datastore"
	"go.chromium.org/infra/unifiedfleet/app/model/inventory"
	"go.chromium.org/infra/unifiedfleet/app/model/registration"
	"go.chromium.org/infra/unifiedfleet/app/util"
)

// TestNlyteAssetRegistration tests the NlyteAssetRegistration function.
func TestNlyteAssetRegistration(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	ftt.Run("Testing NlyteAssetRegistration", t, func(t *ftt.Test) {
		t.Run("Register asset with existing rack", func(t *ftt.Test) {
			rack := mockRack("nlyte-rack-1", "1", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)

			asset := mockAsset("NLYTE001", "eve", "1", "nlyte-rack-1", "1", "nlyte-host-1", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.BeNil)

			// Verify asset is created
			got, err := registration.GetNlyteAsset(ctx, "NLYTE001")
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, got.GetName(), should.Equal(asset.GetName()))

			// Verify that a backing machine is NOT created
			_, err = registration.GetMachine(ctx, "NLYTE001")
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring(NotFound))
		})

		t.Run("Register asset with non-existent rack", func(t *ftt.Test) {
			asset := mockAsset("NLYTE002", "eve", "2", "nlyte-rack-2", "1", "nlyte-host-2", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err := NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("There is no Rack with RackID nlyte-rack-2 in the system"))
		})

		t.Run("Register asset with invalid name", func(t *ftt.Test) {
			rack := mockRack("nlyte-rack-3", "3", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)

			asset := mockAsset("", "eve", "3", "nlyte-rack-3", "1", "nlyte-host-3", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("Missing name"))
		})

		t.Run("Register existing asset", func(t *ftt.Test) {
			ctx := initializeMockAuthDB(ctx, "user:user@example.com", util.AtlLabAdminRealm, util.RegistrationsUpdate, util.RegistrationsCreate)
			rack := mockRack("nlyte-rack-4", "4", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)
			asset := mockAsset("NLYTE004", "eve", "4", "nlyte-rack-4", "1", "nlyte-host-4", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.BeNil)

			// Try to register again
			_, err = NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("exists, cannot create another"))
		})
	})
}

// TestUpdateNlyteAsset tests the UpdateNlyteAsset function.
func TestUpdateNlyteAsset(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	ftt.Run("Testing UpdateNlyteAsset", t, func(t *ftt.Test) {
		t.Run("Update non existent asset", func(t *ftt.Test) {
			rack := mockRack("nlyte-rack-5", "5", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)
			asset := mockAsset("NLYTE005", "eve", "5", "nlyte-rack-5", "1", "nlyte-host-5", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = UpdateNlyteAsset(ctx, asset, &field_mask.FieldMask{Paths: []string{"model"}})
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("unable to update asset NLYTE005"))
		})

		t.Run("Update Nlyte Asset - full update", func(t *ftt.Test) {
			ctx := withAuthorizedAtlUser(ctx)
			rack := mockRack("nlyte-rack-6", "6", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)
			asset := mockAsset("NLYTE006", "eve", "6", "nlyte-rack-6", "1", "nlyte-host-6", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.BeNil)

			updatedAsset := proto.Clone(asset).(*ufspb.Asset)
			updatedAsset.Model = "soraka"
			updatedAsset.Info = &ufspb.AssetInfo{Phase: "DVT"}
			_, err = UpdateNlyteAsset(ctx, updatedAsset, nil)
			assert.Loosely(t, err, should.BeNil)

			got, err := GetNlyteAsset(ctx, "NLYTE006")
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, got.GetModel(), should.Equal("soraka"))
			assert.Loosely(t, got.GetInfo().GetPhase(), should.Equal("DVT"))
		})

		t.Run("Update Nlyte Asset - partial update with mask", func(t *ftt.Test) {
			ctx := withAuthorizedAtlUser(ctx)
			rack := mockRack("nlyte-rack-7", "7", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)
			asset := mockAsset("NLYTE007", "eve", "7", "nlyte-rack-7", "1", "nlyte-host-7", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			asset.Info = &ufspb.AssetInfo{Phase: "PVT"}
			_, err = NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.BeNil)

			updatedAsset := &ufspb.Asset{
				Name:  "NLYTE007",
				Model: "soraka",
				Info:  &ufspb.AssetInfo{Phase: "DVT"},
			}
			_, err = UpdateNlyteAsset(ctx, updatedAsset, &field_mask.FieldMask{Paths: []string{"info.phase"}})
			assert.Loosely(t, err, should.BeNil)

			got, err := GetNlyteAsset(ctx, "NLYTE007")
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, got.GetModel(), should.Equal("eve"))           // not updated
			assert.Loosely(t, got.GetInfo().GetPhase(), should.Equal("DVT")) // updated
		})

		t.Run("Update asset with invalid mask", func(t *ftt.Test) {
			ctx := withAuthorizedAtlUser(ctx)
			rack := mockRack("nlyte-rack-8", "8", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)
			asset := mockAsset("NLYTE008", "eve", "8", "nlyte-rack-8", "1", "nlyte-host-8", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.BeNil)

			// Attempt to update name of the asset
			_, err = UpdateNlyteAsset(ctx, asset, &field_mask.FieldMask{Paths: []string{"name"}})
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("name cannot be updated"))
		})
	})
}

// TestGetNlyteAsset tests the GetNlyteAsset function.
func TestGetNlyteAsset(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	ftt.Run("Testing GetNlyteAsset", t, func(t *ftt.Test) {
		t.Run("Get existing asset", func(t *ftt.Test) {
			rack := mockRack("nlyte-rack-9", "9", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)
			asset := mockAsset("NLYTE009", "eve", "9", "nlyte-rack-9", "1", "nlyte-host-9", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.BeNil)

			got, err := GetNlyteAsset(ctx, "NLYTE009")
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, got.GetName(), should.Equal("NLYTE009"))
		})

		t.Run("Get non-existent asset", func(t *ftt.Test) {
			_, err := GetNlyteAsset(ctx, "NLYTE010")
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("NotFound"))
		})

		t.Run("Get asset with invalid name", func(t *ftt.Test) {
			_, err := GetNlyteAsset(ctx, "")
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring(codes.InvalidArgument.String()))
		})
	})
}

// TestDeleteNlyteAsset tests the DeleteNlyteAsset function.
func TestDeleteNlyteAsset(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	ftt.Run("Testing DeleteNlyteAsset", t, func(t *ftt.Test) {
		t.Run("Delete existing asset", func(t *ftt.Test) {
			ctx = withAuthorizedAtlUser(ctx)
			rack := mockRack("nlyte-rack-11", "11", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)
			asset := mockAsset("NLYTE011", "eve", "11", "nlyte-rack-11", "1", "nlyte-host-11", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = NlyteAssetRegistration(ctx, asset)
			assert.Loosely(t, err, should.BeNil)

			err = DeleteNlyteAsset(ctx, "NLYTE011")
			assert.Loosely(t, err, should.BeNil)

			_, err = GetNlyteAsset(ctx, "NLYTE011")
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("NotFound"))
		})

		t.Run("Delete asset with MachineLSE associated - fail", func(t *ftt.Test) {
			ctx = withAuthorizedAtlUser(ctx)
			rack := mockRack("nlyte-rack-12", "12", ufspb.Zone_ZONE_CHROMEOS6)
			_, err := registration.CreateRack(ctx, rack)
			assert.Loosely(t, err, should.BeNil)
			// Use a regular asset here, as NlyteAssets don't create machines which are required for this test.
			asset := mockAsset("NLYTE012", "eve", "12", "nlyte-rack-12", "1", "nlyte-host-12", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
			_, err = registration.CreateNlyteAsset(ctx, asset)
			assert.Loosely(t, err, should.BeNil)
			lse := &ufspb.MachineLSE{
				Name:     "lse-for-nlyte-12",
				Hostname: "lse-for-nlyte-12",
				Machines: []string{"NLYTE012"},
			}
			_, err = inventory.CreateMachineLSE(ctx, lse)
			assert.Loosely(t, err, should.BeNil)

			err = DeleteNlyteAsset(ctx, "NLYTE012")
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("DUT lse-for-nlyte-12 is referring this Asset"))
		})
	})
}
