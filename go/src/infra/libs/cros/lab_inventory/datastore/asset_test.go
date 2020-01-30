package datastore

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/chromiumos/infra/proto/go/asset"
	"go.chromium.org/luci/appengine/gaetesting"
)

func mockAsset(id string) *asset.ChopsAsset {
	return &asset.ChopsAsset{
		Id:    id,
		Type:  asset.ChopsAsset_ASSET_TAG,
		State: asset.ChopsAsset_DEPLOYED,
		Location: &asset.Location{
			Lab:      "MARS-4",
			Row:      "Phobos-3",
			Rack:     "Deimos-0",
			Shelf:    "Olympus-Mons",
			Position: "Amazonis-Planitia",
			Zone:     "Korolev-2",
		},
	}
}

func assertLocationEqual(a, b *asset.Location) {
	So(a.GetLab(), ShouldEqual, b.GetLab())
	So(a.GetRow(), ShouldEqual, b.GetRow())
	So(a.GetRack(), ShouldEqual, b.GetRack())
	So(a.GetShelf(), ShouldEqual, b.GetShelf())
	So(a.GetPosition(), ShouldEqual, b.GetPosition())
	So(a.GetZone(), ShouldEqual, b.GetZone())
}

func TestAddAsset(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	asset1 := mockAsset("45673456237895")
	asset2 := mockAsset("45673456237896")
	asset3 := mockAsset("45673456237897")
	asset4 := mockAsset("")
	Convey("Add asset to datastore", t, func() {
		Convey("Add asset to datastore", func() {
			req := []*asset.ChopsAsset{asset1}
			res, err := AddAssets(ctx, req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Err, ShouldBeNil)
		})
		Convey("Add existing asset to datastore", func() {
			req := []*asset.ChopsAsset{asset2}
			res, err := AddAssets(ctx, req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Err, ShouldBeNil)
			req2 := []*asset.ChopsAsset{asset2, asset3}
			res2, err := AddAssets(ctx, req2)
			So(err, ShouldBeNil)
			So(res2, ShouldNotBeNil)
			So(res2, ShouldHaveLength, 2)
			So(res2[0].Err, ShouldNotBeNil)
			So(res2[1].Err, ShouldBeNil)
		})
		Convey("Add asset without ID to datastore", func() {
			req := []*asset.ChopsAsset{asset4}
			res, err := AddAssets(ctx, req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Err, ShouldNotBeNil)
		})
	})
}

func TestUpdateAsset(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	asset1 := mockAsset("45673456237895")
	asset2 := mockAsset("45673456237896")
	asset3 := mockAsset("45673456237897")
	asset4 := mockAsset("")
	Convey("Update asset on datastore", t, func() {
		Convey("Update non-existing asset to datastore", func() {
			req := []*asset.ChopsAsset{asset1}
			res, err := UpdateAssets(ctx, req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Err, ShouldNotBeNil)
		})
		Convey("Update existing asset to datastore", func() {
			req := []*asset.ChopsAsset{asset2}
			res, err := AddAssets(ctx, req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Err, ShouldBeNil)
			req2 := []*asset.ChopsAsset{asset2, asset3}
			res2, err := UpdateAssets(ctx, req2)
			So(err, ShouldBeNil)
			So(res2, ShouldNotBeNil)
			So(res2, ShouldHaveLength, 2)
			So(res2[0].Err, ShouldBeNil)
			So(res2[1].Err, ShouldNotBeNil)
		})
		Convey("Update asset without ID to datastore", func() {
			req := []*asset.ChopsAsset{asset4}
			res, err := UpdateAssets(ctx, req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Err, ShouldNotBeNil)
		})
	})
}

func TestGetAssetsByID(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	asset1 := mockAsset("45673456237895")
	asset2 := mockAsset("45673456237896")
	Convey("Get assets from datastore", t, func() {
		Convey("Get asset from ID", func() {
			req := []*asset.ChopsAsset{asset1, asset2}
			res, err := AddAssets(ctx, req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 2)
			So(res[0].Err, ShouldBeNil)
			So(res[1].Err, ShouldBeNil)
			req1 := []string{asset1.GetId(), asset2.GetId()}
			res1 := GetAssetsByID(ctx, req1)
			So(res1, ShouldHaveLength, 2)
			So(res1[0].Err, ShouldBeNil)
			So(res1[1].Err, ShouldBeNil)
			ast1, err := res1[0].Entity.ToChopsAsset()
			So(err, ShouldBeNil)
			ast2, err := res1[1].Entity.ToChopsAsset()
			So(err, ShouldBeNil)
			So(ast1.GetState(), ShouldEqual, asset1.GetState())
			So(ast1.GetType(), ShouldEqual, asset1.GetType())
			So(ast2.GetState(), ShouldEqual, asset2.GetState())
			So(ast2.GetType(), ShouldEqual, asset2.GetType())
			assertLocationEqual(ast1.GetLocation(), asset1.GetLocation())
			assertLocationEqual(ast2.GetLocation(), asset2.GetLocation())
		})
		Convey("Get non-existent asset", func() {
			req1 := []string{"45673456237897"}
			res1 := GetAssetsByID(ctx, req1)
			So(res1, ShouldNotBeNil)
			So(res1, ShouldHaveLength, 1)
			So(res1[0].Err, ShouldNotBeNil)
		})
	})
}

func TestDeleteAsset(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	asset1 := mockAsset("45673456237895")
	asset2 := mockAsset("45673456237896")
	Convey("Delete assets from datastore", t, func() {
		Convey("Delete existing assets", func() {
			req := []*asset.ChopsAsset{asset1, asset2}
			res, err := AddAssets(ctx, req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 2)
			So(res[0].Err, ShouldBeNil)
			So(res[1].Err, ShouldBeNil)
			req1 := []string{asset1.GetId(), asset2.GetId()}
			res1 := DeleteAsset(ctx, req1)
			So(res1, ShouldNotBeNil)
			So(res1, ShouldHaveLength, 2)
			So(res1[0].Err, ShouldBeNil)
			So(res1[1].Err, ShouldBeNil)
		})
		Convey("Delete non-existing assets", func() {
			req1 := []string{"45673456237897"}
			res1 := DeleteAsset(ctx, req1)
			So(res1, ShouldNotBeNil)
			So(res1, ShouldHaveLength, 1)
			So(res1[0].Err, ShouldNotBeNil)
		})
	})
}
