// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package stableversion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"

	"google.golang.org/grpc"

	ufsModels "infra/unifiedfleet/api/v1/models"
	ufsCros "infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsApi "infra/unifiedfleet/api/v1/rpc"
)

// TestRun tests the innerRun function of our command with fake Moblab and Buildbucket clients
// It tests input entirely, partially, and not at all user given
func TestWriteLocalStableVersion(t *testing.T) {
	t.Parallel()

	rv := &RecoveryVersion{
		Board:   "zork",
		Model:   "gumboz",
		Os:      "R115-15474.70.0",
		Fw:      "Google_Berknip.13434.356.0",
		FwImage: "zork-firmware/R87-13434.819.0",
	}

	path := "./tmp/recovery_versions/"
	err := WriteLocalStableVersion(rv, path)
	if err != nil {
		t.Errorf("Unexpected err: %v", err)
	}
	file := fmt.Sprintf("%s%s-%s.json", path, rv.Board, rv.Model)
	if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
		t.Errorf("Unexpected err: %v", err)
	}

	savedRecoveryVersion, err := os.ReadFile(file)
	if err != nil {
		t.Errorf("Unexpected err: %v", err)
	}

	rv2 := &RecoveryVersion{}
	_ = json.Unmarshal([]byte(savedRecoveryVersion), rv2)

	if *rv != *rv2 {
		t.Errorf("Recovery version saved incorrectly")
	}

}

// FakeUFSClient is a mockUFS client that returns hardcoded data. It can also return bad/non-existent data
type FakeUFSClient struct {
	badData bool
}

// GetMachine returns a hardcoded machine.
// If the fake UFS client calling it was designated to have bad data, instead returns machine with all default fields.
func (f *FakeUFSClient) GetMachine(context.Context, *ufsApi.GetMachineRequest, ...grpc.CallOption) (*ufsModels.Machine, error) {
	if f.badData {
		return &ufsModels.Machine{}, nil
	}

	chromeOsMachine := ufsModels.ChromeOSMachine{
		BuildTarget: "ufsBoard",
		Model:       "ufsModel",
	}

	m := ufsModels.Machine_ChromeosMachine{ChromeosMachine: &chromeOsMachine}

	return &ufsModels.Machine{
		Device: &m,
	}, nil
}

func (c *FakeUFSClient) GetMachineLSE(ctx context.Context, req *ufsApi.GetMachineLSERequest, opts ...grpc.CallOption) (*ufsModels.MachineLSE, error) {
	if c.badData {
		return &ufsModels.MachineLSE{}, nil
	}

	servo := ufsCros.Servo{
		ServoSerial:         "ufsSerial",
		DockerContainerName: "ufsDockerContainerName",
	}

	return &ufsModels.MachineLSE{
		Machines: []string{"ufsAssetId"},
		Lse: &ufsModels.MachineLSE_ChromeosMachineLse{
			ChromeosMachineLse: &ufsModels.ChromeOSMachineLSE{
				ChromeosLse: &ufsModels.ChromeOSMachineLSE_DeviceLse{
					DeviceLse: &ufsModels.ChromeOSDeviceLSE{
						Device: &ufsModels.ChromeOSDeviceLSE_Dut{
							Dut: &ufsCros.DeviceUnderTest{
								Peripherals: &ufsCros.Peripherals{
									Servo: &servo,
								},
							},
						},
					},
				},
			},
		},
	}, nil
}

func (c *FakeUFSClient) UpdateMachineLSE(ctx context.Context, req *ufsApi.UpdateMachineLSERequest, opts ...grpc.CallOption) (*ufsModels.MachineLSE, error) {
	return nil, nil
}

func TestFetchMetadataFromUFS(t *testing.T) {
	t.Parallel()

	fakeUFSClient := FakeUFSClient{}
	_, err := fetchMetadataFromUFS(context.Background(), &fakeUFSClient, "test_hostname")
	if err != nil {
		t.Errorf("Unexpected err: %v", err)
	}
}
