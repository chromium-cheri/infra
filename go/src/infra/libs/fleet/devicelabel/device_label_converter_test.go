// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicelabel

import (
	"fmt"
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	"infra/libs/fleet"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufslabconfigpb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

const expectedTotalConvertedLabelNum = 34

// TestConvert tests that Convert can successfully converts a UFS entry to a label-based representation.
func TestConvert(t *testing.T) {
	t.Parallel()

	device, err := ConvertChromeOS(fakeChromeOSDataForConvert)

	assert.Loosely(t, err, should.BeNil)
	assert.Loosely(t, device, should.NotBeNil)
	assert.Loosely(t, len(device.GetDeviceLabels()), should.Equal(expectedTotalConvertedLabelNum))
	for _, l := range device.GetDeviceLabels() {
		verifyForConvert(t, l.GetSchedulableId(), l.GetSchedulableValue())
	}
}

func verifyForConvert(t *testing.T, k string, v *fleet.SchedulableValue) {
	fmt.Println("Verifying Schedulable ID ", k)
	assert.Loosely(t, v.GetSwarmingLabels(), should.Match(expectedLabelsForConvert[k]))
}

var fakeChromeOSDataForConvert = &ufspb.ChromeOSDeviceData{
	Machine: &ufspb.Machine{
		Name: "fake-machine",
		Device: &ufspb.Machine_ChromeosMachine{
			ChromeosMachine: &ufspb.ChromeOSMachine{
				BuildTarget: "fizz-labstation",
				Model:       "fizz-model",
				HasWifiBt:   false,
				IsCbx:       true,
			},
		},
	},
	LabConfig: &ufspb.MachineLSE{
		Lse: &ufspb.MachineLSE_ChromeosMachineLse{
			ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
				ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
					DeviceLse: &ufspb.ChromeOSDeviceLSE{
						Device: &ufspb.ChromeOSDeviceLSE_Dut{
							Dut: &ufslabconfigpb.DeviceUnderTest{
								Hostname: "fake-host",
								Peripherals: &ufslabconfigpb.Peripherals{
									Audio: &ufslabconfigpb.Audio{
										AudioBox:   false,
										AudioCable: true,
									},
									Chameleon: &ufslabconfigpb.Chameleon{
										TrrsType: ufslabconfigpb.Chameleon_TRRS_TYPE_CTIA,
									},
									Wifi: &ufslabconfigpb.Wifi{
										Wificell: true,
									},
									Cable: []*ufslabconfigpb.Cable{
										{
											Type: ufslabconfigpb.CableType_CABLE_AUDIOJACK,
										},
									},
								},
								Pools: []string{
									"DUT_POOL_CQ",
									"test",
								},
								Licenses: []*ufslabconfigpb.License{
									{
										Type: ufslabconfigpb.LicenseType_LICENSE_TYPE_WINDOWS_10_PRO,
									},
								},
							},
						},
					},
				},
			},
		},
	},
	DutState: &ufslabconfigpb.DutState{
		AudioBeamforming:       "fake-beaming",
		AudioLoopbackDongle:    ufslabconfigpb.PeripheralState_BAD_RIBBON_CABLE,
		BluetoothState:         ufslabconfigpb.HardwareState_HARDWARE_NEED_REPLACEMENT,
		CellularModemState:     ufslabconfigpb.HardwareState_HARDWARE_NOT_DETECTED,
		Chameleon:              ufslabconfigpb.PeripheralState_BROKEN,
		Cr50Phase:              ufslabconfigpb.DutState_CR50_PHASE_PVT,
		WifiPeripheralState:    ufslabconfigpb.PeripheralState_WORKING,
		Servo:                  ufslabconfigpb.PeripheralState_NO_SSH,
		ServoUsbState:          ufslabconfigpb.HardwareState_HARDWARE_NORMAL,
		WorkingBluetoothBtpeer: 4,
	},
	HwidData: &ufspb.HwidData{
		Sku:      "123456",
		Stylus:   true,
		Touchpad: true,
		Variant:  "fake-variant",
	},
}

var expectedLabelsForConvert = map[string][]string{
	"label-arc":                      {"False"},
	"label-audio_beamforming":        {"fake-beaming"},
	"label-audio_box":                {"False"},
	"label-audio_cable":              {"True"},
	"label-audio_loopback_dongle":    {"True"},
	"label-bluetooth_state":          {"NEED_REPLACEMENT"},
	"label-cellular_modem_state":     {"NOT_DETECTED"},
	"label-chameleon_state":          {"BROKEN"},
	"label-cr50_phase":               {"CR50_PHASE_PVT"},
	"label-peripheral_wifi_state":    {"WORKING"},
	"label-servo":                    {"True"},
	"label-servo_state":              {"NO_SSH"},
	"label-servo_usb_state":          {"NORMAL"},
	"label-working_bluetooth_btpeer": {"4"},
	"label-bluetooth":                {"False"},
	"label-cbx":                      {"True"},
	"label-fingerprint":              {},
	"label-board":                    {"fizz-labstation"},
	"label-model":                    {"fizz-model"},
	"label-license":                  {"LICENSE_TYPE_WINDOWS_10_PRO"},
	"label-pool":                     {"DUT_POOL_CQ", "test"},
	"label-test_audiojack":           {"True"},
	"label-wifi_on_site":             {"True"},
	"label-trrs_type":                {"CTIA"},
	"label-wificell":                 {"True"},
	"label-hwid_sku":                 {"123456"},
	"label-stylus":                   {"True"},
	"label-touchpad":                 {"True"},
	"label-variant":                  {"fake-variant"},
}
