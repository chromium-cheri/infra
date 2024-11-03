// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"

	ufspb "infra/unifiedfleet/api/v1/models"
	"infra/unifiedfleet/app/model/pbstore"
	ufsutil "infra/unifiedfleet/app/util"
)

func mockAsset(name, model, host string, assettype ufspb.AssetType, zone ufspb.Zone) *ufspb.Asset {
	return &ufspb.Asset{
		Name:  name,
		Type:  assettype,
		Model: model,
		Location: &ufspb.Location{
			BarcodeName: host,
			Zone:        zone,
		},
	}
}

func assertAssetEqual(t *ftt.Test, a, b *ufspb.Asset) {
	assert.Loosely(t, cmp.Equal(a, b, protocmp.Transform()), should.Equal(true))
}

func TestCreateAsset(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	asset1 := mockAsset("C001001", "krane", "cros4-row3-rack5-host4", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
	asset2 := mockAsset("C001001", "Servo V4", "cros5-row3-rack5-host4", ufspb.AssetType_SERVO, ufspb.Zone_ZONE_CHROMEOS5)
	asset3 := mockAsset("", "eve", "cros6-row3-rack5-host4", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS6)
	asset4 := mockAsset("C002002", "eve", "cros7-row3-rack5-host4", ufspb.AssetType_UNDEFINED, ufspb.Zone_ZONE_CHROMEOS7)
	asset6 := mockAsset("C004004", "eve", "cros9-row3-rack5-host4", ufspb.AssetType_DUT, ufspb.Zone_ZONE_UNSPECIFIED)
	asset6.Location = nil
	ftt.Run("Asset.Create", t, func(t *ftt.Test) {
		t.Run("Create new asset", func(t *ftt.Test) {
			err := Asset.NoPerms().Unsafe().Create(ctx, asset1)
			assert.Loosely(t, err, should.BeNil)
		})
		t.Run("Create existing asset", func(t *ftt.Test) {
			err := Asset.NoPerms().Unsafe().Create(ctx, asset2)
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Create asset with invalid name", func(t *ftt.Test) {
			err := Asset.NoPerms().Unsafe().Create(ctx, asset3)
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Create asset without type", func(t *ftt.Test) {
			err := Asset.NoPerms().Unsafe().Create(ctx, asset4)
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Create asset without location", func(t *ftt.Test) {
			err := Asset.NoPerms().Unsafe().Create(ctx, asset6)
			assert.Loosely(t, err, should.NotBeNil)
		})
	})
}

func TestUpdateAsset(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	asset1 := mockAsset("C001001", "krane", "cros4-row3-rack5-host4", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
	asset2 := mockAsset("C001001", "Servo V3", "cros6-row3-rack5-host4", ufspb.AssetType_SERVO, ufspb.Zone_ZONE_CHROMEOS6)
	asset3 := mockAsset("C002002", "Whizz", "cros6-row3-rack5-host4", ufspb.AssetType_LABSTATION, ufspb.Zone_ZONE_CHROMEOS6)
	asset4 := mockAsset("", "Whizz-Labstation", "cros6-row3-rack5-host4", ufspb.AssetType_UNDEFINED, ufspb.Zone_ZONE_CHROMEOS6)
	ftt.Run("Asset.Update", t, func(t *ftt.Test) {
		t.Run("Update existing Asset", func(t *ftt.Test) {
			err := Asset.NoPerms().Unsafe().Create(ctx, asset1)
			assert.Loosely(t, err, should.BeNil)

			err = Asset.NoPerms().Unsafe().Update(ctx, asset2)
			assert.Loosely(t, err, should.BeNil)
		})
		t.Run("Update non-existinent asset", func(t *ftt.Test) {
			err := Asset.Update(ctx, asset3)
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Update asset with invalid name", func(t *ftt.Test) {
			err := Asset.Update(ctx, asset4)
			assert.Loosely(t, err, should.NotBeNil)
		})
	})
}

func TestGetAsset(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	asset1 := mockAsset("C001001", "krane", "cros4-row3-rack5-host4", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
	ftt.Run("Asset.Get", t, func(t *ftt.Test) {
		t.Run("Get asset by existing name", func(t *ftt.Test) {
			err := Asset.NoPerms().Unsafe().Create(ctx, asset1)
			assert.Loosely(t, err, should.BeNil)

			resp, err := Asset.NoPerms().Get(ctx, asset1.GetName())
			assert.Loosely(t, err, should.BeNil)
			assertAssetEqual(t, resp, asset1)
		})
		t.Run("Get asset by non-existent name", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().Get(ctx, "C009009")
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, resp, should.BeNil)
		})
		t.Run("Get asset by invalid name", func(t *ftt.Test) {
			resp, err := Asset.Get(ctx, "")
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, resp, should.BeNil)
		})
	})
}

func TestGetAssetACL(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	asset1 := mockAsset("C002002", "krane", "cros4-row3-rack5-host4", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
	assert.NoErr(t, Asset.NoPerms().Unsafe().Create(ctx, asset1))
	ftt.Run("Asset.Get", t, func(t *ftt.Test) {
		t.Run("Asset.Get - Happy path", func(t *ftt.Test) {
			userCtx := mockUser(ctx, "chromo@chromium.org")
			mockRealmPerms(userCtx, ufsutil.AtlLabAdminRealm, ufsutil.RegistrationsGet)
			resp, err := Asset.Get(userCtx, asset1.GetName())
			assert.Loosely(t, err, should.BeNil)
			assertAssetEqual(t, resp, asset1)
		})
		t.Run("Asset.Get - No user", func(t *ftt.Test) {
			resp, err := Asset.Get(ctx, asset1.GetName())
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("Internal"))
			assert.Loosely(t, resp, should.BeNil)
		})
		t.Run("Asset.Get - No perms", func(t *ftt.Test) {
			userCtx := mockUser(ctx, "chromo@chromium.org")
			resp, err := Asset.Get(userCtx, asset1.GetName())
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("PermissionDenied"))
			assert.Loosely(t, resp, should.BeNil)
		})
		t.Run("Asset.Get - Missing perms", func(t *ftt.Test) {
			userCtx := mockUser(ctx, "chromo@chromium.org")
			mockRealmPerms(userCtx, ufsutil.AtlLabAdminRealm, ufsutil.RegistrationsList)
			mockRealmPerms(userCtx, ufsutil.AtlLabAdminRealm, ufsutil.InventoriesList)
			mockRealmPerms(userCtx, ufsutil.AtlLabAdminRealm, ufsutil.InventoriesGet)
			resp, err := Asset.Get(userCtx, asset1.GetName())
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("PermissionDenied"))
			assert.Loosely(t, resp, should.BeNil)
		})
		t.Run("Asset.Get - Missing realms", func(t *ftt.Test) {
			userCtx := mockUser(ctx, "chromo@chromium.org")
			mockRealmPerms(userCtx, ufsutil.BrowserLabAdminRealm, ufsutil.RegistrationsGet)
			mockRealmPerms(userCtx, ufsutil.AcsLabAdminRealm, ufsutil.RegistrationsGet)
			mockRealmPerms(userCtx, ufsutil.SatLabInternalUserRealm, ufsutil.RegistrationsGet)
			mockRealmPerms(userCtx, ufsutil.AtlLabChromiumAdminRealm, ufsutil.RegistrationsGet)
			resp, err := Asset.Get(userCtx, asset1.GetName())
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, err.Error(), should.ContainSubstring("PermissionDenied"))
			assert.Loosely(t, resp, should.BeNil)
		})
	})
}

func TestDeleteAsset(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	asset1 := mockAsset("C001001", "krane", "cros4-row3-rack5-host4", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
	ftt.Run("Asset.Remove", t, func(t *ftt.Test) {
		t.Run("Delete asset by existing name", func(t *ftt.Test) {
			cerr := Asset.NoPerms().Unsafe().Create(ctx, asset1)
			assert.Loosely(t, cerr, should.BeNil)

			err := Asset.NoPerms().Delete(ctx, asset1.GetName())
			assert.Loosely(t, err, should.BeNil)

			res, err := Asset.NoPerms().Get(ctx, asset1.GetName())
			assert.Loosely(t, res, should.BeNil)
			assert.Loosely(t, err, should.ErrLike("no such entity"))
		})
		t.Run("Delete asset by non-existing name", func(t *ftt.Test) {
			err := Asset.NoPerms().Unsafe().Remove(ctx, "C000000")
			assert.Loosely(t, err, should.ErrLike("no such entity"))
		})
		t.Run("Delete asset - invalid name", func(t *ftt.Test) {
			err := Asset.NoPerms().Unsafe().Remove(ctx, "")
			assert.Loosely(t, err, should.ErrLike("invalid key"))
		})
	})
}

func TestListAssets(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	assets := make([]*ufspb.Asset, 0, 10)
	for i := 0; i < 10; i++ {
		asset := mockAsset(fmt.Sprintf("C00000%d", i), "eve", fmt.Sprintf("cros4-row3-rack5-host%d", i), ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
		assert.NoErr(t, Asset.NoPerms().Unsafe().Create(ctx, asset))
		assets = append(assets, asset)
	}
	ftt.Run("Asset.Page", t, func(t *ftt.Test) {
		t.Run("List assets - page_token invalid", func(t *ftt.Test) {
			resp, nextPageToken, err := Asset.NoPerms().Page(ctx, nil, 5, "abc", false)
			assert.Loosely(t, resp, should.BeNil)
			assert.Loosely(t, nextPageToken, should.BeEmpty)
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("List assets - Full listing with no pagination", func(t *ftt.Test) {
			resp, nextPageToken, err := Asset.NoPerms().Page(ctx, nil, 10, "", false)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, nextPageToken, should.NotBeEmpty)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.Match(assets))
		})

		t.Run("List assets - listing with pagination", func(t *ftt.Test) {
			resp, nextPageToken, err := Asset.NoPerms().Page(ctx, nil, 3, "", false)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, nextPageToken, should.NotBeEmpty)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.Match(assets[:3]))

			resp, _, err = Asset.NoPerms().Page(ctx, nil, 7, nextPageToken, false)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.Match(assets[3:]))
		})
	})
}

func TestListAssetsACL(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	assets := make([]*ufspb.Asset, 0, 20)
	for i := 0; i < 10; i++ {
		asset := mockAsset(fmt.Sprintf("C00000%d", i), "eve", fmt.Sprintf("chromeos4-row3-rack5-host%d", i), ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
		err := Asset.NoPerms().Unsafe().Create(ctx, asset)
		assert.NoErr(t, err)
		assets = append(assets, asset)
	}
	for i := 0; i < 10; i++ {
		asset := mockAsset(fmt.Sprintf("C00001%d", i), "eve", fmt.Sprintf("chromeos5-row3-rack5-host%d", i), ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS5)
		err := Asset.NoPerms().Unsafe().Create(ctx, asset)
		assert.NoErr(t, err)
		assets = append(assets, asset)
	}
	// User bat has permissions in atl lab
	ctxBat := auth.WithState(ctx, &authtest.FakeState{
		Identity: "user:bat@man.com",
		IdentityPermissions: []authtest.RealmPermission{
			{
				Realm:      ufsutil.AtlLabAdminRealm,
				Permission: ufsutil.RegistrationsList,
			},
		},
	})
	// User spider has permissions in both atl and acs lab
	ctxSpider := auth.WithState(ctx, &authtest.FakeState{
		Identity: "user:spider@man.com",
		IdentityPermissions: []authtest.RealmPermission{
			{
				Realm:      ufsutil.AtlLabAdminRealm,
				Permission: ufsutil.RegistrationsList,
			},
			{
				Realm:      ufsutil.AcsLabAdminRealm,
				Permission: ufsutil.RegistrationsList,
			},
		},
	})
	// User mermaid has no permissions
	ctxMermaid := auth.WithState(ctx, &authtest.FakeState{
		Identity: "user:mermaid@man.com",
	})
	// Anonymous User has no permissions
	ctx = auth.WithState(ctx, &authtest.FakeState{})

	ftt.Run("Asset.Page", t, func(t *ftt.Test) {
		t.Run("List assets - AnonymousUser", func(t *ftt.Test) {
			// User anonymous sees nothing
			resp, nextPageToken, err := Asset.Page(ctx, nil, 100, "", false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.BeNil)
			assert.Loosely(t, nextPageToken, should.BeEmpty)
		})
		t.Run("List assets - filter on realm", func(t *ftt.Test) {
			// User bat cannot filter on realm
			resp, nextPageToken, err := Asset.Page(ctxBat, map[string][]interface{}{"realm": {"test"}}, 3, "", false)
			assert.Loosely(t, err, should.NotBeNil)
			assert.Loosely(t, resp, should.BeNil)
			assert.Loosely(t, nextPageToken, should.BeEmpty)
		})
		t.Run("List assets - happy path, no permissions", func(t *ftt.Test) {
			// User mermaid has no permissions, sees nothing
			resp, nextPageToken, err := Asset.Page(ctxMermaid, nil, 100, "", false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.BeNil)
			assert.Loosely(t, nextPageToken, should.BeEmpty)
		})
		t.Run("List assets - happy path, single realm", func(t *ftt.Test) {
			// User bat has permissions only for ATL and sees only those assets
			resp, nextPageToken, err := Asset.Page(ctxBat, nil, 3, "", false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, resp, should.Match(assets[:3]))
			assert.Loosely(t, nextPageToken, should.NotBeEmpty)

			resp, nextPageToken, err = Asset.Page(ctxBat, nil, 100, nextPageToken, false)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.Match(assets[3:10]))
			assert.Loosely(t, nextPageToken, should.BeEmpty)
		})
		t.Run("List assets - happy path, two realms", func(t *ftt.Test) {
			// User spider has permissions for both ATL and ACS. sees all the assets
			resp, nextPageToken, err := Asset.Page(ctxSpider, nil, 3, "", false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, resp, should.Match(assets[:3]))
			assert.Loosely(t, nextPageToken, should.NotBeEmpty)

			resp, nextPageToken, err = Asset.Page(ctxSpider, nil, 7, nextPageToken, false)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.Match(assets[3:10]))
			assert.Loosely(t, nextPageToken, should.NotBeEmpty)

			resp, nextPageToken, err = Asset.Page(ctxSpider, nil, 100, nextPageToken, false)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.Match(assets[10:]))
			assert.Loosely(t, nextPageToken, should.BeEmpty)
		})
		t.Run("List assets - happy path, two realms, zone filter", func(t *ftt.Test) {
			// User spider has permissions for both ATL and ACS. But filters for chromeos4 so sees only those assets
			resp, nextPageToken, err := Asset.Page(ctxSpider, map[string][]interface{}{"zone": {"ZONE_CHROMEOS4"}}, 3, "", false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, resp, should.Match(assets[:3]))
			assert.Loosely(t, nextPageToken, should.NotBeEmpty)

			resp, nextPageToken, err = Asset.Page(ctxSpider, map[string][]interface{}{"zone": {"ZONE_CHROMEOS4"}}, 100, nextPageToken, false)
			assert.Loosely(t, resp, should.NotBeNil)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.Match(assets[3:10]))
			assert.Loosely(t, nextPageToken, should.BeEmpty)
		})
		t.Run("List assets - happy path, one realms, wrong zone filter", func(t *ftt.Test) {
			// User bat has permissions for ATL. Attempts to filter on zone chromeos5
			resp, nextPageToken, err := Asset.Page(ctxBat, map[string][]any{"zone": {"ZONE_CHROMEOS5"}}, 100, "", false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.BeNil)
			assert.Loosely(t, nextPageToken, should.BeEmpty)
		})
	})
}

func TestBatchUpdateAssets(t *testing.T) {
	t.Parallel()
	ftt.Run("Asset.UpdateMulti", t, func(t *ftt.Test) {
		ctx := gaetesting.TestingContextWithAppID("go-test")
		datastore.GetTestable(ctx).Consistent(true)
		assets := make([]*ufspb.Asset, 0, 4)
		for i := 0; i < 4; i++ {
			asset := mockAsset(fmt.Sprintf("C0000%d0", i), "eve", fmt.Sprintf("cros4-row3-rack5-host%d", i), ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
			err := Asset.NoPerms().Unsafe().Create(ctx, asset)
			assert.Loosely(t, err, should.BeNil)
			asset.Model = "krane"
			assets = append(assets, asset)
		}
		t.Run("BatchUpdate all assets", func(t *ftt.Test) {
			errs := Asset.NoPerms().Unsafe().UpdateMulti(ctx, assets)
			assert.Loosely(t, errs, should.BeNil)
		})
		t.Run("BatchUpdate existing and invalid assets", func(t *ftt.Test) {
			asset := mockAsset("", "krane", "cros4-row3-rack5-host4", ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
			assets = append(assets, asset)
			err := Asset.UpdateMulti(ctx, assets)
			assert.Loosely(t, err, should.NotBeNil)
		})
	})
}

func TestGetAllAssets(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	ftt.Run("Asset.FilterAll", t, func(t *ftt.Test) {
		t.Run("Asset.FilterAll - Emtpy database", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, nil, false)
			assert.Loosely(t, len(resp), should.BeZero)
			assert.Loosely(t, err, should.BeNil)
		})
		t.Run("Asset.FilterAll - non-empty database", func(t *ftt.Test) {
			assets := make([]*ufspb.Asset, 0, 10)
			for i := 0; i < 10; i++ {
				asset := mockAsset(fmt.Sprintf("C000300%d", i), "eve", fmt.Sprintf("cros6-row7-rack5-host%d", i), ufspb.AssetType_DUT, ufspb.Zone_ZONE_CHROMEOS4)
				err := Asset.NoPerms().Unsafe().Create(ctx, asset)
				assert.Loosely(t, err, should.BeNil)
				assets = append(assets, asset)
			}
			resp, err := Asset.NoPerms().FilterAll(ctx, nil, false)
			assert.Loosely(t, len(resp), should.Equal(10))
			assert.Loosely(t, len(assets), should.Equal(10))
			assert.Loosely(t, assets, should.Match(resp))
			assert.Loosely(t, err, should.BeNil)
		})
	})
}

func TestQueryAssetByPropertyName(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	// Add some assets to the database to test
	assets := []*ufspb.Asset{
		{
			Name:  "A1",
			Type:  ufspb.AssetType_DUT,
			Model: "test",
			Location: &ufspb.Location{
				Zone: ufspb.Zone_ZONE_CHROMEOS6,
				Rack: "chromeos6-row1-rack1",
			},
			Info: &ufspb.AssetInfo{
				Model:       "test",
				BuildTarget: "notest",
				Phase:       "14",
			},
			Tags: []string{"dut", "no-battery"},
		},
		{
			Name:  "B1",
			Type:  ufspb.AssetType_LABSTATION,
			Model: "labtest",
			Location: &ufspb.Location{
				Zone: ufspb.Zone_ZONE_CHROMEOS6,
				Rack: "chromeos6-row1-rack1",
			},
			Info: &ufspb.AssetInfo{
				Model:       "labtest",
				BuildTarget: "labnotest",
				Phase:       "15",
			},
			Tags: []string{"labstation", "pending decommission"},
		},
		{
			Name: "S1",
			Type: ufspb.AssetType_SERVO,
			Location: &ufspb.Location{
				Zone: ufspb.Zone_ZONE_CHROMEOS6,
				Rack: "chromeos6-row1-rack1",
			},
			Tags: []string{"servo v4", "stable"},
		},
		{
			Name:  "A2",
			Type:  ufspb.AssetType_DUT,
			Model: "test",
			Location: &ufspb.Location{
				Zone: ufspb.Zone_ZONE_CHROMEOS2,
				Rack: "chromeos2-row2-rack1",
			},
			Info: &ufspb.AssetInfo{
				Model:       "test",
				BuildTarget: "notest",
				Phase:       "14",
			},
			Tags: []string{"dut", "no-battery"},
		},
		{
			Name:  "B2",
			Type:  ufspb.AssetType_LABSTATION,
			Model: "labtest",
			Location: &ufspb.Location{
				Zone: ufspb.Zone_ZONE_CHROMEOS2,
				Rack: "chromeos2-row2-rack1",
			},
			Info: &ufspb.AssetInfo{
				Model:       "labtest",
				BuildTarget: "labnotest",
				Phase:       "15",
			},
			Tags: []string{"labstation", "pending decommission"},
		},
		{
			Name: "S2",
			Type: ufspb.AssetType_SERVO,
			Location: &ufspb.Location{
				Zone: ufspb.Zone_ZONE_CHROMEOS2,
				Rack: "chromeo2-row2-rack1",
			},
			Tags: []string{"servo v4", "stable"},
		},
	}
	for _, asset := range assets {
		assert.NoErr(t, Asset.NoPerms().Unsafe().Create(ctx, asset))
	}
	ftt.Run("Asset.FilterAll", t, func(t *ftt.Test) {
		t.Run("Asset.FilterAll - NotFound", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("rack", "chromeosπ-rowk-rackh"), false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.BeNil)
		})
		t.Run("Asset.FilterAll - type; keys only", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("type", "LABSTATION"), true)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0].Name, should.Equal("B1"))
			assert.Loosely(t, resp[1].Name, should.Equal("B2"))
		})
		t.Run("Asset.FilterAll - zone; keys only", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("zone", "ZONE_CHROMEOS6"), true)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(3))
			assert.Loosely(t, resp[0].Name, should.Equal("A1"))
			assert.Loosely(t, resp[1].Name, should.Equal("B1"))
			assert.Loosely(t, resp[2].Name, should.Equal("S1"))
		})
		t.Run("Asset.FilterAll - phase; keys only", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("phase", "14"), true)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0].Name, should.Equal("A1"))
			assert.Loosely(t, resp[1].Name, should.Equal("A2"))
		})
		t.Run("Asset.FilterAll - tags; keys only", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("tags", "servo v4"), true)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0].Name, should.Equal("S1"))
			assert.Loosely(t, resp[1].Name, should.Equal("S2"))
		})
		t.Run("Asset.FilterAll - model; keys only", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("model", "test"), true)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0].Name, should.Equal("A1"))
			assert.Loosely(t, resp[1].Name, should.Equal("A2"))
		})
		t.Run("Asset.FilterAll - build_target; keys only", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("build_target", "labnotest"), true)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0].Name, should.Equal("B1"))
			assert.Loosely(t, resp[1].Name, should.Equal("B2"))
		})
		t.Run("Asset.FilterAll - type", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("type", "LABSTATION"), false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0].Name, should.Equal("B1"))
			assert.Loosely(t, resp[1].Name, should.Equal("B2"))
		})
		t.Run("Asset.FilterAll - zone", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("zone", "ZONE_CHROMEOS6"), false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(3))
			assert.Loosely(t, resp[0], should.Match(assets[0])) // DUT A1
			assert.Loosely(t, resp[1], should.Match(assets[1])) // Labstation B1
			assert.Loosely(t, resp[2], should.Match(assets[2])) // Servo S1
		})
		t.Run("Asset.FilterAll - phase", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("phase", "14"), false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0], should.Match(assets[0])) // DUT A1
			assert.Loosely(t, resp[1], should.Match(assets[3])) // DUT A2
		})
		t.Run("Asset.FilterAll - tags", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("tags", "servo v4"), false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0], should.Match(assets[2])) // Servo S1
			assert.Loosely(t, resp[1], should.Match(assets[5])) // Servo S2
		})
		t.Run("Asset.FilterAll - model", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("model", "test"), false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0], should.Match(assets[0])) // DUT A1
			assert.Loosely(t, resp[1], should.Match(assets[3])) // DUT A2
		})
		t.Run("Asset.FilterAll - build_target", func(t *ftt.Test) {
			resp, err := Asset.NoPerms().FilterAll(ctx, pbstore.F("build_target", "labnotest"), false)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, resp, should.HaveLength(2))
			assert.Loosely(t, resp[0], should.Match(assets[1])) // Labstation B1
			assert.Loosely(t, resp[1], should.Match(assets[4])) // Labstation B2
		})
	})
}
