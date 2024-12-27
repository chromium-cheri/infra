// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicelabel

import (
	"testing"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	ufspb "infra/unifiedfleet/api/v1/models"
	ufslabconfigpb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

// TestConvert tests that Convert can successfully converts a UFS entry to a label-based representation.
func TestConvert(t *testing.T) {
	t.Parallel()

	device, err := ConvertChromeOS(fakeChromeOSData)
	assert.Loosely(t, err, should.BeNil)
	assert.Loosely(t, device, should.NotBeNil)
	assert.Loosely(t, len(device.GetDeviceLabels()), should.Equal(1))
	for _, l := range device.GetDeviceLabels() {
		verify(t, l.GetSchedulableId(), l.GetValue())
	}
}

func verify(t *testing.T, k string, v *anypb.Any) {
	// Logic will be added later if v is an array®
	assert.Loosely(t, v.String(), should.Equal(expectedLabels[k]))
}

var fakeChromeOSData = &ufspb.ChromeOSDeviceData{
	Machine: &ufspb.Machine{
		Name: "fake-machine",
		Device: &ufspb.Machine_ChromeosMachine{
			ChromeosMachine: &ufspb.ChromeOSMachine{
				BuildTarget: "fizz-labstation",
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
								},
							},
						},
					},
				},
			},
		},
	},
	DutState: &ufslabconfigpb.DutState{
		AudioBeamforming:    "fake-beaming",
		AudioLoopbackDongle: ufslabconfigpb.PeripheralState_BAD_RIBBON_CABLE,
	},
}

var expectedLabels = map[string]string{
	"label-arc":                   "false",
	"label-audio_beamforming":     "fake-beaming",
	"label-audio_box":             "false",
	"label-audio_cable":           "true",
	"label-audio_loopback_dongle": "true",
}
