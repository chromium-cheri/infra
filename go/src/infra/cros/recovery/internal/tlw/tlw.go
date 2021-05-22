// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tlw

import (
	"context"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"go.chromium.org/luci/common/errors"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

type UFSClient interface {
	GetSchedulingUnit(ctx context.Context, req *ufsAPI.GetSchedulingUnitRequest, opts ...grpc.CallOption) (rsp *ufspb.SchedulingUnit, err error)
	GetChromeOSDeviceData(ctx context.Context, req *ufsAPI.GetChromeOSDeviceDataRequest, opts ...grpc.CallOption) (rsp *ufspb.ChromeOSDeviceData, err error)
}

type CSAClient interface {
	GetStableVersion(ctx context.Context, in *fleet.GetStableVersionRequest, opts ...grpc.CallOption) (*fleet.GetStableVersionResponse, error)
}

type tlwClient struct {
	csaClient CSAClient
	ufsClient UFSClient
}

func NewTLW(ufs UFSClient, csa CSAClient) Access {
	c := &tlwClient{
		ufsClient: ufs,
		csaClient: csa,
	}
	return c
}

// Ping the device related to resource name.
func (c *tlwClient) Ping(ctx context.Context, resourceName string) (bool, error) {
	// return Ping(resourceName)
	return true, nil
}

// Execute command on the device related to resource name.
func (c *tlwClient) Run(ctx context.Context, resourceName, command string) *RunResult {
	return &RunResult{
		Command:  command,
		ExitCode: 1,
		Stdout:   "",
		Stderr:   "Not implemented",
	}
}

// Execute command on servo related to resource name.
// Commands will be run against servod on servo-host.
func (c *tlwClient) CallServod(ctx context.Context, resourceName, command string) *tls.CallServoResponse {
	return &tls.CallServoResponse{
		Value: &xmlrpc.Value{
			ScalarOneof: &xmlrpc.Value_String_{
				String_: "Not Implemented",
			},
		},
		Fault: true,
	}
}

// Copy file to destination device from local.
func (c *tlwClient) CopyFileTo(ctx context.Context, req *CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Copy file from destination device to local.
func (c *tlwClient) CopyFileFrom(ctx context.Context, req *CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Copy directory to destination device from local, recursively.
func (c *tlwClient) CopyDirectoryTo(ctx context.Context, req *CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Copy directory from destination device to local, recursively.
func (c *tlwClient) CopyDirectoryFrom(ctx context.Context, req *CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Manage power supply for requested.
func (c *tlwClient) SetPowerSupply(ctx context.Context, req *SetPowerSupplyRequest) *SetPowerSupplyResponse {
	return &SetPowerSupplyResponse{
		Status: PowerSupplyResponseStatusError,
		// Error details
		Reason: "Not Implemented",
	}
}

// Provide list of resources names related to target unit.
func (c *tlwClient) ListResourcesForUnit(ctx context.Context, unitName string) ([]string, error) {
	if unitName == "" {
		return nil, errors.Reason("Unit is not specified").Err()
	}
	log.Printf("Try to get unit data")
	// Try to get record of multi-dut units.
	suReq := &ufsAPI.GetSchedulingUnitRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.SchedulingUnitCollection, unitName),
	}
	su, err := c.ufsClient.GetSchedulingUnit(ctx, suReq)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			log.Printf("tlw: multi-dut unit record is not found for %s; %s", unitName, err)
		} else {
			return nil, errors.Annotate(err, "list resources per unit").Err()
		}
	} else {
		var resourceNames []string
		for _, hostname := range su.GetMachineLSEs() {
			resourceNames = append(resourceNames, hostname)
		}
		return resourceNames, nil
	}
	ddReq := &ufsAPI.GetChromeOSDeviceDataRequest{Hostname: unitName}
	dd, err := c.ufsClient.GetChromeOSDeviceData(ctx, ddReq)
	if err != nil {
		return nil, errors.Annotate(err, "list resources per unit").Err()
	}
	if dd.GetLabConfig() == nil {
		return nil, errors.Reason("Received wrong data for unit: %s", unitName).Err()
	}
	return []string{dd.GetLabConfig().GetName()}, nil
}

// Get DUT info per requested resource name from inventory.
func (c *tlwClient) GetDut(ctx context.Context, resourceName string) (*Dut, error) {
	log.Printf("\n\nReceived request to get data fro   -> %s", resourceName)
	req := &ufsAPI.GetChromeOSDeviceDataRequest{Hostname: resourceName}
	dd, err := c.ufsClient.GetChromeOSDeviceData(ctx, req)
	if err != nil {
		return nil, errors.Annotate(err, "list resources per unit").Err()
	}
	if dd.GetLabConfig() == nil {
		return nil, errors.Reason("Failed to get DUT info by : %s", resourceName).Err()
	}
	if dd.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut() != nil {
		return adaptUfsDutToTlwDutSpec(dd)
	}
	if dd.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetLabstation() != nil {
		return adaptUfsLabstationToTlwDutSpec(dd)
	}
	return nil, nil
}
func adaptUfsDutToTlwDutSpec(data *ufspb.ChromeOSDeviceData) (*Dut, error) {
	d := &Dut{
		Name: data.GetLabConfig().GetName(),
	}
	return d, nil
}
func adaptUfsLabstationToTlwDutSpec(data *ufspb.ChromeOSDeviceData) (*Dut, error) {
	d := &Dut{
		Name: data.GetLabConfig().GetName(),
	}
	return d, nil
}

// Update DUT info into inventory.
func (c *tlwClient) UpdateDut(ctx context.Context, dut *Dut) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}
