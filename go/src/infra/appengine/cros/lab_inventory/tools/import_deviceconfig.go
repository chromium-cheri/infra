// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"cloud.google.com/go/bigquery"
	"context"
	"fmt"
	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/auth"
	"log"
	"os"
	"time"
	//"go.chromium.org/luci/auth/client/authcli"
	"github.com/golang/protobuf/proto"
	dev_proto "go.chromium.org/chromiumos/infra/proto/go/device"
	"go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	apibq "infra/appengine/cros/lab_inventory/api/bigquery"
	api "infra/appengine/cros/lab_inventory/api/v1"
	"infra/libs/skylab/inventory"
)

func dumpDC(duts []*inventory.DeviceUnderTest, dcMap map[string]*dev_proto.Config) error {
	m := make(map[string]*dev_proto.Config)
	mh := make(map[string]string)
	for _, olddut := range duts {
		specs := olddut.GetCommon()
		newDeviceConfig := getDC(specs)
		idStr := getIDForDeviceConfig(newDeviceConfig)
		curDC, ok := m[idStr]
		if ok && curDC.String() != newDeviceConfig.String() {
			fmt.Println(curDC)
			fmt.Println(newDeviceConfig)
			return errors.New(fmt.Sprintf("multiple device config for same ID: %s\nhost %s vs host %s", idStr, mh[idStr], specs.GetHostname()))
		}
		m[idStr] = newDeviceConfig
		mh[idStr] = specs.GetHostname()

	}

	ctx := context.Background()
	if err := uploadToBq(ctx, m); err != nil {
		log.Fatalf("upload error %s", err)
	}
	return nil
}

var boardMap = map[string]string{
	"cave":                    "glados",
	"caroline":                "glados",
	"chell":                   "glados",
	"caroline-ndktranslation": "glados",
	"auron_yuna":              "auron",
	"auron_paine":             "auron",
	"samus":                   "auron",
	"banon":                   "strago",
	"setzer":                  "strago",
	"relm":                    "strago",
	"sabin":                   "strago",
	"kefka":                   "strago",
	"terra":                   "strago",
	"edgar":                   "strago",
	"cyan":                    "strago",
	"wizpig":                  "strago",
	"ultima":                  "strago",
	"reks":                    "strago",
	"celes":                   "strago",
	"bob":                     "gru",
	"kevin":                   "gru",
	"kip":                     "rambi",
	"heli":                    "rambi",
	"quawks":                  "rambi",
	"gnawty":                  "rambi",
	"ninja":                   "rambi",
	"banjo":                   "rambi",
	"winky":                   "rambi",
	"candy":                   "rambi",
	"enguarde":                "rambi",
	"swanky":                  "rambi",
	"sumo":                    "rambi",
	"squawks":                 "rambi",
	"orco":                    "rambi",
	"snappy":                  "reef",
	"sand":                    "reef",
	"pyro":                    "reef",
	"veyron_jaq":              "veyron_pinky",
	"veyron_minnie":           "veyron_pinky",
	"veyron_speedy":           "veyron_pinky",
	"veyron_tiger":            "veyron_pinky",
	"veyron_jerry":            "veyron_pinky",
	"veyron_rialto":           "veyron_pinky",
	"veyron_mighty":           "veyron_pinky",
	"veyron_mickey":           "veyron_pinky",
	"veyron_fievel":           "veyron_pinky",
	"peppy":                   "slippy",
	"monroe":                  "beltino",
	"zako":                    "beltino",
	"panther":                 "beltino",
	"tricky":                  "beltino",
	"nyan_big":                "nyan",
	"nyan_blaze":              "nyan",
	"nyan_kitty":              "nyan",
	"falco_li":                "slippy",
	"falco":                   "slippy",
	"elm":                     "oak",
	"hana":                    "oak",
	"guado-kernelnext":        "guado",
}

var modelMap = map[string]string{
	"falco_li":         "falco",
	"guado-kernelnext": "guado",
	"arcada_signed":    "arcada",
	"sarien_signed":    "sarien",
}

func getDC(specs *inventory.CommonDeviceSpecs) *dev_proto.Config {
	platform, ok := boardMap[specs.GetLabels().GetBoard()]
	if !ok {
		platform = specs.GetLabels().GetBoard()
	}
	model, ok := modelMap[specs.Labels.GetModel()]
	if !ok {
		model = specs.Labels.GetModel()
	}
	dcID := &dev_proto.ConfigId{
		PlatformId: &dev_proto.PlatformId{
			Value: platform,
		},
		ModelId: &dev_proto.ModelId{
			Value: model,
		},
		VariantId: &dev_proto.VariantId{
			Value: specs.Labels.GetSku(),
		},
		BrandId: &dev_proto.BrandId{
			Value: specs.Labels.GetBrand(),
		},
	}
	dc := &dev_proto.Config{
		Id: dcID,
	}
	ConvertCommonToDC(specs, dc)
	return dc
}

// ConvertCommonToDC converts the git-based skylab inventory to device configs.
func ConvertCommonToDC(spec *inventory.CommonDeviceSpecs, dc *dev_proto.Config) {
	// In case spec labels don't contain capabilities or peripherals.
	c := spec.GetLabels().GetCapabilities()
	p := spec.GetLabels().GetPeripherals()
	if c != nil {
		dc.GpuFamily = c.GetGpuFamily()
		switch c.GetGraphics() {
		case "gl":
			dc.Graphics = dev_proto.Config_GRAPHICS_GL
		case "gles":
			dc.Graphics = dev_proto.Config_GRAPHICS_GLE
		default:
			dc.Graphics = dev_proto.Config_GRAPHICS_UNSPECIFIED
		}
		if c.GetBluetooth() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_BLUETOOTH)
		}
		if c.GetFlashrom() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_FLASHROM)
		}
		if c.GetHotwording() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_HOTWORDING)
		}
		if c.GetInternalDisplay() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_INTERNAL_DISPLAY)
		}
		if c.GetLucidsleep() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_LUCID_SLEEP)
		}
		if c.GetWebcam() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_WEBCAM)
		}
		if c.GetTouchpad() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_TOUCHPAD)
		}
		if c.GetTouchscreen() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_TOUCHSCREEN)
		}
		if c.GetDetachablebase() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_DETACHABLE_KEYBOARD)
		}
		if c.GetFingerprint() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_FINGERPRINT)
		}
		if p != nil && p.GetStylus() {
			dc.HardwareFeatures = append(dc.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_STYLUS)
		}
		switch c.GetPower() {
		case "AC_only":
			dc.Power = dev_proto.Config_POWER_SUPPLY_AC_ONLY
		case "battery":
			dc.Power = dev_proto.Config_POWER_SUPPLY_BATTERY
		default:
			dc.Power = dev_proto.Config_POWER_SUPPLY_UNSPECIFIED
		}
		switch c.GetStorage() {
		case "hdd":
			dc.Storage = dev_proto.Config_STORAGE_HDD
		case "mmc":
			dc.Storage = dev_proto.Config_STORAGE_MMC
		case "nvme":
			dc.Storage = dev_proto.Config_STORAGE_NVME
		case "ssd":
			dc.Storage = dev_proto.Config_STORAGE_SSD
		case "ufs":
			dc.Storage = dev_proto.Config_STORAGE_UFS
		default:
			dc.Storage = dev_proto.Config_STORAGE_UNSPECIFIED
		}

		if len(spec.GetLabels().GetCtsCpu()) > 0 {
			switch spec.GetLabels().GetCtsCpu()[0] {
			case inventory.SchedulableLabels_CTS_CPU_X86:
				dc.Cpu = dev_proto.Config_X86
			case inventory.SchedulableLabels_CTS_CPU_ARM:
				dc.Cpu = dev_proto.Config_ARM
			default:
				dc.Cpu = dev_proto.Config_ARCHITECTURE_UNDEFINED
			}
		}

		for _, video := range c.GetVideoAcceleration() {
			switch video {
			case inventory.HardwareCapabilities_VIDEO_ACCELERATION_H264:
				dc.VideoAccelerationSupports = append(dc.VideoAccelerationSupports, dev_proto.Config_VIDEO_ACCELERATION_H264)
			case inventory.HardwareCapabilities_VIDEO_ACCELERATION_ENC_H264:
				dc.VideoAccelerationSupports = append(dc.VideoAccelerationSupports, dev_proto.Config_VIDEO_ACCELERATION_ENC_H264)
			case inventory.HardwareCapabilities_VIDEO_ACCELERATION_VP8:
				dc.VideoAccelerationSupports = append(dc.VideoAccelerationSupports, dev_proto.Config_VIDEO_ACCELERATION_VP8)
			case inventory.HardwareCapabilities_VIDEO_ACCELERATION_ENC_VP8:
				dc.VideoAccelerationSupports = append(dc.VideoAccelerationSupports, dev_proto.Config_VIDEO_ACCELERATION_ENC_VP8)
			case inventory.HardwareCapabilities_VIDEO_ACCELERATION_VP9:
				dc.VideoAccelerationSupports = append(dc.VideoAccelerationSupports, dev_proto.Config_VIDEO_ACCELERATION_VP9)
			case inventory.HardwareCapabilities_VIDEO_ACCELERATION_ENC_VP9:
				dc.VideoAccelerationSupports = append(dc.VideoAccelerationSupports, dev_proto.Config_VIDEO_ACCELERATION_ENC_VP9)
			case inventory.HardwareCapabilities_VIDEO_ACCELERATION_VP9_2:
				dc.VideoAccelerationSupports = append(dc.VideoAccelerationSupports, dev_proto.Config_VIDEO_ACCELERATION_VP9_2)
			case inventory.HardwareCapabilities_VIDEO_ACCELERATION_ENC_VP9_2:
				dc.VideoAccelerationSupports = append(dc.VideoAccelerationSupports, dev_proto.Config_VIDEO_ACCELERATION_ENC_VP9_2)
			default:
			}
		}
	}
}

var authOptions = auth.Options{
	Method:                 auth.ServiceAccountMethod,
	ServiceAccountJSONPath: os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
}

func getClient(ctx context.Context, server string) (api.InventoryClient, error) {
	authn := auth.NewAuthenticator(ctx, auth.SilentLogin, authOptions)
	h, err := authn.Client()
	if err != nil {
		return nil, err
	}
	return api.NewInventoryPRPCClient(&prpc.Client{
		C: h,
		//Host: "cros-lab-inventory.appspot.com",
		Host: server,
	}), nil
}

func uploadToBq(ctx context.Context, m map[string]*dev_proto.Config) error {
	project := "cros-lab-inventory"
	datasetID := "inventory"
	table := "lab"
	client, err := bigquery.NewClient(ctx, project)
	if err != nil {
		return err
	}
	up := bq.NewUploader(ctx, client, datasetID, table)
	up.SkipInvalidRows = true
	up.IgnoreUnknownValues = true
	msgs := make([]proto.Message, 0, len(m))
	now, _ := ptypes.TimestampProto(time.Now().UTC())
	for id, dc := range m {
		msgs = append(msgs, &apibq.DeviceConfigInventory{
			Id:          id,
			Config:      dc,
			UpdatedTime: now,
		})
	}
	fmt.Println("going upload ", len(msgs))
	return up.Put(ctx, msgs...)
}
