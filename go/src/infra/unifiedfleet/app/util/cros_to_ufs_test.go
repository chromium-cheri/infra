// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

import (
	"testing"

	"github.com/golang/protobuf/proto"
	. "github.com/smartystreets/goconvey/convey"

	device "go.chromium.org/chromiumos/infra/proto/go/device"
	lab "go.chromium.org/chromiumos/infra/proto/go/lab"
	manufacturing "go.chromium.org/chromiumos/infra/proto/go/manufacturing"
	invV2Api "infra/appengine/cros/lab_inventory/api/v1"
	"infra/unifiedfleet/app/frontend/fake"
)

var mockDUT = &lab.ChromeOSDevice_Dut{
	Dut: &lab.DeviceUnderTest{
		Hostname: "test_host",
		Pools:    []string{"DUT_POOL_QUOTA", "hotrod"},
		Peripherals: &lab.Peripherals{
			Servo: &lab.Servo{
				ServoHostname: "test_servo",
				ServoPort:     int32(9999),
				ServoSerial:   "test_servo_serial",
				ServoType:     "v3",
			},
			Chameleon: &lab.Chameleon{
				ChameleonPeripherals: []lab.ChameleonType{
					lab.ChameleonType_CHAMELEON_TYPE_BT_BLE_HID,
					lab.ChameleonType_CHAMELEON_TYPE_BT_PEER,
				},
				AudioBoard: true,
			},
			Rpm: &lab.RPM{
				PowerunitName:   "test_power_unit_name",
				PowerunitOutlet: "test_power_unit_outlet",
			},
			ConnectedCamera: []*lab.Camera{
				{
					CameraType: lab.CameraType_CAMERA_HUDDLY,
				},
				{
					CameraType: lab.CameraType_CAMERA_PTZPRO2,
				},
			},
			Audio: &lab.Audio{
				AudioBox: true,
				Atrus:    true,
			},
			Wifi: &lab.Wifi{
				Wificell:    true,
				AntennaConn: lab.Wifi_CONN_CONDUCTIVE,
				Router:      lab.Wifi_ROUTER_802_11AX,
			},
			Touch: &lab.Touch{
				Mimo: true,
			},
			Carrier:   "att",
			Camerabox: true,
			CameraboxInfo: &lab.Camerabox{
				Facing: lab.Camerabox_FACING_BACK,
			},
			Chaos: true,
			Cable: []*lab.Cable{
				{
					Type: lab.CableType_CABLE_AUDIOJACK,
				},
				{
					Type: lab.CableType_CABLE_USBAUDIO,
				},
				{
					Type: lab.CableType_CABLE_USBPRINTING,
				},
				{
					Type: lab.CableType_CABLE_HDMIAUDIO,
				},
			},
			SmartUsbhub: true,
		},
	},
}

var mockLabstation = &lab.ChromeOSDevice_Labstation{
	Labstation: &lab.Labstation{
		Hostname: "test_servo",
		Servos: []*lab.Servo{{
			ServoHostname: "test_servo",
			ServoPort:     int32(9999),
			ServoSerial:   "test_servo_serial",
			ServoType:     "v3",
		}},
		Rpm: &lab.RPM{
			PowerunitName:   "test_power_unit_name",
			PowerunitOutlet: "test_power_unit_outlet3",
		},
		Pools: []string{"labstation_main"},
	},
}

var mockLabConfig = &invV2Api.ListCrosDevicesLabConfigResponse_LabConfig{
	Config: &lab.ChromeOSDevice{
		Id: &lab.ChromeOSDeviceID{
			Value: "test_dut",
		},
		SerialNumber: "test_serial",
		ManufacturingId: &manufacturing.ConfigID{
			Value: "test_hwid",
		},
		DeviceConfigId: &device.ConfigId{
			PlatformId: &device.PlatformId{
				Value: "coral",
			},
			ModelId: &device.ModelId{
				Value: "test_model",
			},
			VariantId: &device.VariantId{
				Value: "test_variant",
			},
		},
	},
}

func TestCopyDUT(t *testing.T) {
	Convey("Verify copyDUT", t, func() {
		Convey("happy path", func() {
			mockLabConfig := fake.GetMockDUT()
			newDUT := copyDUT(mockLabConfig)
			nb, err := proto.Marshal(newDUT)
			So(err, ShouldBeNil)
			ob, err := proto.Marshal(mockLabConfig.Config.GetDut())
			So(err, ShouldBeNil)
			So(nb, ShouldResemble, ob)
		})
	})
}

func TestCopyLabstation(t *testing.T) {
	Convey("Verify copyLabstation", t, func() {
		Convey("happy path", func() {
			mockLabConfig := fake.GetMockLabstation()
			newL := copyLabstation(mockLabConfig)
			nb, err := proto.Marshal(newL)
			So(err, ShouldBeNil)
			ob, err := proto.Marshal(mockLabConfig.GetConfig().GetLabstation())
			So(err, ShouldBeNil)
			So(nb, ShouldResemble, ob)
		})
	})
}
