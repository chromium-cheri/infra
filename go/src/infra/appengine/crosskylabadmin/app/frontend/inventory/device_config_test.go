// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package inventory

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"golang.org/x/net/context"

	"infra/appengine/crosskylabadmin/app/config"
	"infra/appengine/crosskylabadmin/app/frontend/internal/fakes"
	"infra/appengine/crosskylabadmin/app/frontend/internal/gitstore"
	"infra/libs/skylab/inventory"
)

func setDeviceConfigsHelper(ctx context.Context, gitC *fakes.GitilesClient, pIDs, mIDs, vIDs, bIDs, GPUs []string) error {
	if len(pIDs) != len(mIDs) || len(mIDs) != len(vIDs) || len(vIDs) != len(bIDs) || len(bIDs) != len(GPUs) {
		return errors.Reason("inconsistent length of platforms, models, variants, brands, or gpus").Err()
	}
	configs := make([]testDeviceConfig, 0, len(pIDs))
	for i := range pIDs {
		configs = append(configs, testDeviceConfig{
			platformID: pIDs[i],
			modelID:    mIDs[i],
			variantID:  vIDs[i],
			brandID:    bIDs[i],
			gpuFamily:  GPUs[i],
		})
	}
	return setDeviceConfigs(ctx, gitC, configs)
}

func getDeviceConfigIDStrHelper(ctx context.Context, pIDs, mIDs, vIDs, bIDs []string) ([]string, error) {
	if len(pIDs) != len(mIDs) || len(mIDs) != len(vIDs) || len(vIDs) != len(bIDs) {
		return nil, errors.Reason("inconsistent length of platforms, models, variants or brands").Err()
	}
	dcIDs := make([]string, len(pIDs), len(pIDs))
	for i := range pIDs {
		dcIDs[i] = getDeviceConfigIDStr(ctx, pIDs[i], mIDs[i], vIDs[i], bIDs[i])
	}
	return dcIDs, nil
}

func TestGetDeviceConfig(t *testing.T) {
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	Convey("Get device config", t, func() {
		pIDs := []string{"coral"}
		mIDs := []string{"mmm"}
		vIDs := []string{"vvv"}
		bIDs := []string{"bbb"}
		GPUs := []string{"GGG"}
		err := setDeviceConfigsHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)
		So(err, ShouldBeNil)
		deviceConfigs, err := GetDeviceConfig(ctx, tf.FakeGitiles)
		So(err, ShouldBeNil)
		So(deviceConfigs, ShouldHaveLength, 1)
		dcIDs, err := getDeviceConfigIDStrHelper(ctx, pIDs, mIDs, vIDs, bIDs)
		So(err, ShouldBeNil)
		So(deviceConfigs[dcIDs[0]].GetGpuFamily(), ShouldEqual, GPUs[0])
	})
}

func TestSaveDeviceConfig(t *testing.T) {
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	Convey("Save device config", t, func() {
		pIDs := []string{"board1", "board2"}
		mIDs := []string{"model1", "model2"}
		vIDs := []string{"variant1", "variant2"}
		bIDs := []string{"brand1", "brand2"}
		GPUs := []string{"gpu1", "gpu2"}
		err := setDeviceConfigsHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)
		So(err, ShouldBeNil)
		deviceConfigs, err := GetDeviceConfig(ctx, tf.FakeGitiles)
		So(err, ShouldBeNil)
		err = SaveDeviceConfig(ctx, deviceConfigs)
		So(err, ShouldBeNil)

		dcIDs, err := getDeviceConfigIDStrHelper(ctx, pIDs, mIDs, vIDs, bIDs)
		So(err, ShouldBeNil)
		dc0 := deviceConfigEntity{ID: dcIDs[0]}
		if err = datastore.Get(ctx, &dc0); err != nil {
			t.Errorf("fail to get successful device by id %s", dcIDs[0])
		}
		dc1 := deviceConfigEntity{ID: dcIDs[1]}
		if err = datastore.Get(ctx, &dc1); err != nil {
			t.Errorf("fail to get successful device by id %s", dcIDs[1])
		}
		g0, err := getGpuFromDeviceConfigEntity(&dc0)
		if err != nil {
			t.Errorf(err.Error())
		}
		g1, err := getGpuFromDeviceConfigEntity(&dc1)
		if err != nil {
			t.Errorf(err.Error())
		}
		So(g0, ShouldEqual, GPUs[0])
		So(g1, ShouldEqual, GPUs[1])
	})
}

func TestSyncDeviceConfig(t *testing.T) {
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	Convey("Sync device config with empty old labels", t, func() {
		l := &inventory.SchedulableLabels{}
		err := SyncDeviceConfig(ctx, l)
		So(err, ShouldNotBeNil)
	})

	Convey("Sync device config with existing device config ID", t, func() {
		pIDs := []string{"board1", "board2"}
		mIDs := []string{"model1", "model2"}
		vIDs := []string{"variant1", "variant2"}
		bIDs := []string{"brand1", "brand2"}
		GPUs := []string{"gpu1", "gpu2"}
		err := setDeviceConfigsHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)
		So(err, ShouldBeNil)
		deviceConfigs, err := GetDeviceConfig(ctx, tf.FakeGitiles)
		So(err, ShouldBeNil)
		err = SaveDeviceConfig(ctx, deviceConfigs)
		So(err, ShouldBeNil)

		l := newSchedulableLabels(pIDs[0], mIDs[0], vIDs[0], bIDs[0])
		err = SyncDeviceConfig(ctx, l)
		So(err, ShouldBeNil)
		So(l.GetCapabilities().GetGpuFamily(), ShouldEqual, GPUs[0])
	})

	Convey("Sync device config with non-existing device config ID", t, func() {
		pIDs := []string{"board1", "board2"}
		mIDs := []string{"model1", "model2"}
		vIDs := []string{"variant1", "variant2"}
		bIDs := []string{"brand1", "brand2"}
		GPUs := []string{"gpu1", "gpu2"}
		err := setDeviceConfigsHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)
		So(err, ShouldBeNil)
		deviceConfigs, err := GetDeviceConfig(ctx, tf.FakeGitiles)
		So(err, ShouldBeNil)
		err = SaveDeviceConfig(ctx, deviceConfigs)
		So(err, ShouldBeNil)

		l := newSchedulableLabels(pIDs[0], mIDs[1], vIDs[0], bIDs[1])
		err = SyncDeviceConfig(ctx, l)
		So(err, ShouldBeNil)
	})
}

func getGpuFromDeviceConfigEntity(dce *deviceConfigEntity) (string, error) {
	dc, err := unmashalDeviceConfig(dce)
	if err != nil {
		return "", err
	}
	return dc.GetGpuFamily(), nil
}

func newSchedulableLabels(board, model, variant, brand string) *inventory.SchedulableLabels {
	return &inventory.SchedulableLabels{
		Board: &board,
		Model: &model,
		Sku:   &variant,
		Brand: &brand,
		Capabilities: &inventory.HardwareCapabilities{
			Atrus:           new(bool),
			Bluetooth:       new(bool),
			Detachablebase:  new(bool),
			Carrier:         new(inventory.HardwareCapabilities_Carrier),
			Flashrom:        new(bool),
			GpuFamily:       new(string),
			Graphics:        new(string),
			Hotwording:      new(bool),
			InternalDisplay: new(bool),
			Lucidsleep:      new(bool),
			Modem:           new(string),
			Power:           new(string),
			Storage:         new(string),
			Telephony:       new(string),
			Touchpad:        new(bool),
			Webcam:          new(bool),
		},
		Peripherals: &inventory.Peripherals{
			AudioBoard:          new(bool),
			AudioBox:            new(bool),
			AudioLoopbackDongle: new(bool),
			Chameleon:           new(bool),
			ChameleonType:       new(inventory.Peripherals_ChameleonType),
			Conductive:          new(bool),
			Huddly:              new(bool),
			Mimo:                new(bool),
			Servo:               new(bool),
			Stylus:              new(bool),
			Wificell:            new(bool),
		},
	}
}

const dut = `duts {
  common {
    environment: ENVIRONMENT_STAGING
    hostname: "dut_hostname"
    id: "dut_id_1"
    labels {
      capabilities {
        bluetooth: true
        carrier: CARRIER_INVALID
        gpu_family: "GGG"
        graphics: ""
        internal_display: true
        power: "battery"
        storage: "mmc"
        webcam: true
        touchpad: true
        video_acceleration: VIDEO_ACCELERATION_H264
        video_acceleration: VIDEO_ACCELERATION_ENC_H264
        video_acceleration: VIDEO_ACCELERATION_VP8
        video_acceleration: VIDEO_ACCELERATION_ENC_VP8
        video_acceleration: VIDEO_ACCELERATION_ENC_VP9
      }
      critical_pools: DUT_POOL_SUITES
      model: "link"
      peripherals {
        stylus: true
      }
    }
  }
}
`

func TestUpdateDeviceConfig(t *testing.T) {
	Convey("Update DUTs with empty device config", t, func() {
		ctx := testingContext()
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		err := setDeviceConfigs(ctx, tf.FakeGitiles, []testDeviceConfig{})
		So(err, ShouldBeNil)
		deviceConfigs, err := GetDeviceConfig(ctx, tf.FakeGitiles)
		So(err, ShouldBeNil)
		tf.FakeGitiles.SetInventory(
			config.Get(ctx).Inventory,
			fakes.InventoryData{
				Lab: []byte(dut),
			},
		)

		store := gitstore.NewInventoryStore(tf.FakeGerrit, tf.FakeGitiles)
		err = store.Refresh(ctx)
		So(err, ShouldBeNil)
		url, err := updateDeviceConfig(tf.C, deviceConfigs, store)
		So(err, ShouldBeNil)
		So(url, ShouldNotContainSubstring, config.Get(ctx).Inventory.GerritHost)
	})

	Convey("Update DUTs as device config changes", t, func() {
		ctx := testingContext()
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		pIDs := []string{""}
		mIDs := []string{"link"}
		vIDs := []string{""}
		bIDs := []string{""}
		GPUs := []string{"GGG"}
		err := setDeviceConfigsHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)
		So(err, ShouldBeNil)
		deviceConfigs, err := GetDeviceConfig(ctx, tf.FakeGitiles)
		So(err, ShouldBeNil)

		err = tf.FakeGitiles.SetInventory(config.Get(ctx).Inventory, fakes.InventoryData{
			Lab: inventoryBytesFromDUTs([]testInventoryDut{
				{"dut_id_1", "dut_hostname", "link", "DUT_POOL_SUITES"},
			}),
		})
		store := gitstore.NewInventoryStore(tf.FakeGerrit, tf.FakeGitiles)
		err = store.Refresh(ctx)
		So(err, ShouldBeNil)
		url, err := updateDeviceConfig(tf.C, deviceConfigs, store)
		So(err, ShouldBeNil)
		So(url, ShouldEndWith, fmt.Sprintf("%d", tf.FakeGerrit.GetLastChangeNumber()))
	})

	Convey("Update DUTs with non-existing device config", t, func() {
		ctx := testingContext()
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		pIDs := []string{""}
		mIDs := []string{"non-link"}
		vIDs := []string{""}
		bIDs := []string{""}
		GPUs := []string{"GGG"}
		err := setDeviceConfigsHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)
		So(err, ShouldBeNil)
		deviceConfigs, err := GetDeviceConfig(ctx, tf.FakeGitiles)
		So(err, ShouldBeNil)

		err = tf.FakeGitiles.SetInventory(config.Get(ctx).Inventory, fakes.InventoryData{
			Lab: inventoryBytesFromDUTs([]testInventoryDut{
				{"dut_id_1", "dut_hostname", "link", "DUT_POOL_SUITES"},
			}),
		})
		store := gitstore.NewInventoryStore(tf.FakeGerrit, tf.FakeGitiles)
		err = store.Refresh(ctx)
		So(err, ShouldBeNil)
		url, err := updateDeviceConfig(tf.C, deviceConfigs, store)
		So(err, ShouldBeNil)
		So(url, ShouldNotContainSubstring, config.Get(ctx).Inventory.GerritHost)
	})

	Convey("Update DUTs with exactly same device config", t, func() {
		ctx := testingContext()
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		pIDs := []string{""}
		mIDs := []string{"link"}
		vIDs := []string{""}
		bIDs := []string{""}
		GPUs := []string{"GGG"}
		err := setDeviceConfigsHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)
		So(err, ShouldBeNil)

		deviceConfigs, err := GetDeviceConfig(ctx, tf.FakeGitiles)
		So(err, ShouldBeNil)
		tf.FakeGitiles.SetInventory(
			config.Get(ctx).Inventory,
			fakes.InventoryData{
				Lab: []byte(dut),
			},
		)

		store := gitstore.NewInventoryStore(tf.FakeGerrit, tf.FakeGitiles)
		err = store.Refresh(ctx)
		So(err, ShouldBeNil)
		url, err := updateDeviceConfig(tf.C, deviceConfigs, store)
		So(err, ShouldBeNil)
		So(url, ShouldNotContainSubstring, config.Get(ctx).Inventory.GerritHost)
	})
}
