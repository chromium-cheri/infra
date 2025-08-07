// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package duts

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

func TestDeviceSerials(t *testing.T) {

	duts := []*labapi.Dut{
		{
			Id: &labapi.Dut_Id{Value: "Dut1"},
			DutType: &labapi.Dut_Chromeos{
				Chromeos: &labapi.Dut_ChromeOS{
					Ssh: &labapi.IpEndpoint{Address: "host1", Port: 22},
				},
			},
		},
		{
			Id: &labapi.Dut_Id{Value: "CompanionDut"},
			DutType: &labapi.Dut_Android_{
				Android: &labapi.Dut_Android{
					AssociatedHostname: &labapi.IpEndpoint{Address: "a1", Port: 22},
					DutModel:           &labapi.DutModel{BuildTarget: "XYZ", ModelName: "pixel6"},
					SerialNumber:       "ABC123",
				},
			},
		},
		{
			Id: &labapi.Dut_Id{Value: "DevBoard1"},
			DutType: &labapi.Dut_Devboard_{
				Devboard: &labapi.Dut_Devboard{},
			},
		},
		{
			Id: &labapi.Dut_Id{Value: "Dut2"},
			DutType: &labapi.Dut_Chromeos{
				Chromeos: &labapi.Dut_ChromeOS{
					Ssh: &labapi.IpEndpoint{Address: "host2", Port: 22},
				},
			},
		},
	}

	wanted := []string{"host1:5555", "ABC123", "host2:5555"}
	got, err := ExtractSerials(duts)
	if err != nil {
		t.Error("failed to call DerviceSerials mismatch", err)
	}
	if diff := cmp.Diff(got, wanted); diff != "" {
		t.Errorf("DerviceSerials mismatch (-got +want):\n%s", diff)
	}
}
