// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dumper

import (
	"context"
	"fmt"
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"
	"google.golang.org/protobuf/encoding/protojson"

	ufsdevice "infra/unifiedfleet/api/v1/models/chromeos/device"
	"infra/unifiedfleet/app/config"
	"infra/unifiedfleet/app/external"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/util"
)

func grantBoardModelPerms(ctx context.Context, boardModels ...string) context.Context {
	perms := []authtest.RealmPermission{}

	for _, bm := range boardModels {
		perms = append(perms, authtest.RealmPermission{
			Realm:      fmt.Sprintf("chromeos:%s", bm),
			Permission: util.ConfigurationsGet,
		})
	}

	newCtx := auth.WithState(ctx, &authtest.FakeState{
		Identity:            "user:root@lab.com",
		IdentityPermissions: perms,
	})

	return newCtx
}

func ConstantRealmAssigner(d *ufsdevice.Config) string {
	return "chromeos:realm"
}

// TestSyncDeviceConfigs verifies the e2e sync works as expected
func TestSyncDeviceConfigs(t *testing.T) {
	t.Parallel()

	ctx := memory.UseWithAppID(context.Background(), ("dev~infra-unified-fleet-system"))
	ctx = external.WithTestingContext(ctx)
	ctx = grantBoardModelPerms(ctx, "board1-model1", "board2-model2", "realm")

	Convey("When sync is run with a valid config", t, func() {
		namespaceToRealmAssignerMap = map[string]configuration.RealmAssignerFunc{
			"random-ns":             configuration.BoardModelRealmAssigner,
			util.OSPartnerNamespace: ConstantRealmAssigner,
		}
		ctx = config.Use(ctx, &config.Config{
			DeviceConfigsPushConfigs: &config.DeviceConfigPushConfigs{
				ConfigsPath: "test_device_config",
				Enabled:     true,
			},
		})

		err := syncDeviceConfigs(ctx)
		So(err, ShouldBeNil)

		Convey("DeviceConfigs should be fetchable in all namespaces specified", func() {
			for ns := range namespaceToRealmAssignerMap {
				ctx, err := util.SetupDatastoreNamespace(ctx, ns)
				So(err, ShouldBeNil)

				cfg, err := configuration.GetDeviceConfigACL(ctx, configuration.GetConfigID("board1", "model1", ""))
				So(cfg, ShouldResembleProto, expectedConfigs[0])
				So(err, ShouldBeNil)
				cfg2, err := configuration.GetDeviceConfigACL(ctx, configuration.GetConfigID("board2", "model2", ""))
				So(cfg2, ShouldResembleProto, expectedConfigs[1])
				So(err, ShouldBeNil)
			}
		})
		Convey("DeviceConfigs should only be fetchable in namespaces specified", func() {
			ctx, err := util.SetupDatastoreNamespace(ctx, "fake")
			So(err, ShouldBeNil)

			cfg, err := configuration.GetDeviceConfigACL(ctx, configuration.GetConfigID("board1", "model1", ""))
			So(cfg, ShouldBeNil)
			So(err, ShouldBeError)
			cfg2, err := configuration.GetDeviceConfigACL(ctx, configuration.GetConfigID("board2", "model2", ""))
			So(cfg2, ShouldBeNil)
			So(err, ShouldBeError)
		})
	})
}

// expectedConfigs contain the configs we read from the fake configs
// will be blank on any issue with the configs
var expectedConfigs = getExpectedConfigs()

func getExpectedConfigs() []*ufsdevice.Config {
	cfgs := &ufsdevice.AllConfigs{}
	content, err := os.ReadFile("../frontend/fake/device_config.cfg")
	if err != nil {
		return cfgs.Configs
	}
	if err := protojson.Unmarshal(content, cfgs); err != nil {
		return cfgs.Configs
	}
	return cfgs.Configs
}
