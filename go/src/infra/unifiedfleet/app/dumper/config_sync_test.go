// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dumper

import (
	"io/ioutil"
	"strings"
	"testing"

	"github.com/golang/protobuf/jsonpb"
	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/appengine/gaetesting"
	. "go.chromium.org/luci/common/testing/assertions"

	ufsdevice "infra/unifiedfleet/api/v1/models/chromeos/device"
	"infra/unifiedfleet/app/config"
	"infra/unifiedfleet/app/external"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/util"
)

func TestSyncDeviceConfigs(t *testing.T) {
	t.Parallel()

	ctx := gaetesting.TestingContextWithAppID("dev~infra-unified-fleet-system")
	ctx = external.WithTestingContext(ctx)

	Convey("When sync is run with a valid config", t, func() {
		namespaceToRealmAssignerMap = map[string]configuration.RealmAssignerFunc{
			util.OSNamespace:        configuration.BoardModelRealmAssigner,
			util.OSPartnerNamespace: configuration.BlankRealmAssigner,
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

				cfg, err := configuration.GetDeviceConfig(ctx, configuration.GetConfigID("Board1", "Model1", ""))
				So(cfg, ShouldResembleProto, expectedConfigs[0])
				So(err, ShouldBeNil)
				cfg2, err := configuration.GetDeviceConfig(ctx, configuration.GetConfigID("Board2", "Model2", ""))
				So(cfg2, ShouldResembleProto, expectedConfigs[1])
				So(err, ShouldBeNil)
			}
		})
	})
}

var expectedConfigs = getExpectedConfigs()

func getExpectedConfigs() []*ufsdevice.Config {
	cfgs := &ufsdevice.AllConfigs{}
	content, err := ioutil.ReadFile("../frontend/fake/device_config.cfg")
	if err != nil {
		return cfgs.Configs
	}
	(&jsonpb.Unmarshaler{AllowUnknownFields: true}).Unmarshal(strings.NewReader(string(content)), cfgs)
	return cfgs.Configs
}
