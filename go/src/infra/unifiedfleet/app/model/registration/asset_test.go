package registration

import (
	//	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/appengine/gaetesting"
	//	. "go.chromium.org/luci/common/testing/assertions"
	"go.chromium.org/luci/gae/service/datastore"

	ufspb "infra/unifiedfleet/api/v1/proto"
	//	. "infra/unifiedfleet/app/model/datastore"
)

func mockAsset(name, assettype, model, host string) *ufspb.Asset {
	return &ufspb.Asset{
		Name:  name,
		Type:  assettype,
		Model: model,
		Location: &ufspb.Location{
			BarcodeName: host,
		},
	}
}

func TestCreateAsset(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	asset1 := mockAsset("C001001", "DUT", "krane", "cros4-row3-rack5-host4")
	asset2 := mockAsset("C001001", "Servo", "Servo V4", "cros5-row3-rack5-host4")
	asset3 := mockAsset("", "DUT", "eve", "cros6-row3-rack5-host4")
	asset4 := mockAsset("C002002", "", "eve", "cros7-row3-rack5-host4")
	asset5 := mockAsset("C003003", "DUT", "", "cros8-row3-rack5-host4")
	asset6 := mockAsset("C004004", "DUT", "eve", "cros9-row3-rack5-host4")
	asset6.Location = nil
	Convey("CreateAsset", t, func() {
		Convey("Create new asset", func() {
			_, err := CreateAsset(ctx, asset1)
			So(err, ShouldBeNil)
		})
		Convey("Create existing asset", func() {
			_, err := CreateAsset(ctx, asset2)
			So(err, ShouldNotBeNil)
		})
		Convey("Create asset with invalid id", func() {
			_, err := CreateAsset(ctx, asset3)
			So(err, ShouldNotBeNil)
		})
		Convey("Create asset without type", func() {
			_, err := CreateAsset(ctx, asset4)
			So(err, ShouldNotBeNil)
		})
		Convey("Create asset without model", func() {
			_, err := CreateAsset(ctx, asset5)
			So(err, ShouldNotBeNil)
		})
		Convey("Create asset without location", func() {
			_, err := CreateAsset(ctx, asset6)
			So(err, ShouldNotBeNil)
		})
	})
}
