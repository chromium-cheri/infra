// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"bytes"
	"testing"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/kylelemons/godebug/pretty"

	"go.chromium.org/chromiumos/infra/proto/go/device"
)

const fullDeviceConfig = `
{
	"configs": [
		{
			"id": {
				"platformId": {
					"value": "Coral"
				},
				"modelId": {
					"value": "whitetip"
				},
				"variantId": {
					"value": "82"
				},
				"brandId": {
					"value": ""
				}
			},
			"carrier": "",
			"formFactor": "FORM_FACTOR_UNSPECIFIED",
			"gpuFamily": "",
			"graphics": "GRAPHICS_UNSPECIFIED",
			"hardwareFeatures": [
				"HARDWARE_FEATURE_BLUETOOTH",
				"HARDWARE_FEATURE_INTERNAL_DISPLAY",
				"HARDWARE_FEATURE_WEBCAM",
				"HARDWARE_FEATURE_TOUCHPAD",
				"HARDWARE_FEATURE_STYLUS"
			],
			"modem": "",
			"power": "POWER_SUPPLY_BATTERY",
			"storage": "STORAGE_MMC",
			"videoAccelerationSupports": [
				"VIDEO_ACCELERATION_H264",
				"VIDEO_ACCELERATION_ENC_H264",
				"VIDEO_ACCELERATION_VP8",
				"VIDEO_ACCELERATION_ENC_VP8",
				"VIDEO_ACCELERATION_ENC_VP9"
			]
		}
	]
}
`

const fullCommonSpec = `
id: "id1"
hostname: "host1"
labels: {
	capabilities: {
		carrier: 0
		graphics: ""
		gpu_family: ""
		bluetooth: true
		internal_display: true
		webcam: true
		touchpad: true
		modem: ""
		power: "battery"
		storage: "mmc"
		video_acceleration: 1
		video_acceleration: 2
		video_acceleration: 3
		video_acceleration: 4
		video_acceleration: 6
	}
	peripherals: {
		stylus: true
	}
}
`

const testCommonSpec = `
id: "id1"
hostname: "host1"
labels: {
	capabilities: {
		bluetooth: false
		internal_display: true
		webcam: false
		touchpad: true
		power: "AC_only"
		storage: "nvme"
		video_acceleration: 2
	}
	peripherals: {
		stylus: false
	}
}
`

var (
	unmarshaler = jsonpb.Unmarshaler{AllowUnknownFields: true}
)

func TestConvertDeviceConfig(t *testing.T) {
	allConfigs := device.AllConfigs{}
	unmarshaler.Unmarshal(bytes.NewReader([]byte(fullDeviceConfig)), &allConfigs)
	var want CommonDeviceSpecs
	if err := proto.UnmarshalText(fullCommonSpec, &want); err != nil {
		t.Fatalf("error unmarshalling example common specs: %s", err.Error())
	}
	var got CommonDeviceSpecs
	if err := proto.UnmarshalText(testCommonSpec, &got); err != nil {
		t.Fatalf("error unmarshalling testing common specs: %s", err.Error())
	}
	ConvertDeviceConfig(allConfigs.Configs[0], &got)
	if diff := pretty.Compare(want, got); diff != "" {
		t.Errorf("device config differ -want +got, %s", diff)
	}
}
