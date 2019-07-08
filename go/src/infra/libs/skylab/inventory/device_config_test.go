// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"testing"

	"github.com/golang/protobuf/proto"
	"github.com/kylelemons/godebug/pretty"

	"go.chromium.org/chromiumos/infra/proto/go/device"
)

const fullDeviceConfig = `
id: {
	platform_id: {
		value: "Coral"
	}
	model_id: {
		value: "Astronaut"
	}
	variant_id: {
		value: "8"
	}
	brand_id: {
		value: "XXYZ"
	}
}
carrier: "att"
form_factor: 2
gpu_family: "haswell"
graphics: 2
hardware_features: 2
hardware_features: 4
hardware_features: 7
hardware_features: 8
modem: "altair-alt3100"
power: 2
storage: 4
video_acceleration_supports: 2
video_acceleration_supports: 6
` 

const fullCommonSpec = `
id: "id1"
hostname: "host1"
labels: {
	capabilities: {
		carrier: 1
		gpu_family: "haswell"
		graphics: "gles"
		flashrom: true
		internal_display: true
		touchpad: true
		modem: "altair-alt3100"
		power: "AC_only"
		storage: "nvme"
		video_acceleration: 2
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
		carrier: 2
		gpu_family: "abc"
		graphics: ""
		flashrom: false
		internal_display: true
		touchpad: false
		modem: "alt3100"
		power: "battery"
		storage: "ssd"
		video_acceleration: 2
	}
	peripherals: {
		stylus: false
	}
}
`

func TestConvertDeviceConfig(t *testing.T) {
	var dc device.Config
	if err := proto.UnmarshalText(fullDeviceConfig, &dc); err != nil {
		t.Fatalf("error unmarshalling example device config: %s", err.Error())
	}
	var want CommonDeviceSpecs
	if err := proto.UnmarshalText(fullCommonSpec, &want); err != nil {
		t.Fatalf("error unmarshalling example common specs: %s", err.Error())
	}
	var got CommonDeviceSpecs
	if err := proto.UnmarshalText(testCommonSpec, &got); err != nil {
		t.Fatalf("error unmarshalling testing common specs: %s", err.Error())
	}
	ConvertDeviceConfig(&dc, &got)
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf("device config differ -want +got, %s", diff)
	}
}