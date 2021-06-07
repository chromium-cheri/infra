// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package localtlw provides local implementation of TLW Access.
package localtlw

import (
	"context"
	"log"
	"net"
	"strconv"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cros/recovery/internal/localtlw/dutinfo"
	"infra/cros/recovery/tlw"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// UFSClient is a client that knows how to work with UFS RPC methods.
type UFSClient interface {
	GetSchedulingUnit(ctx context.Context, req *ufsAPI.GetSchedulingUnitRequest, opts ...grpc.CallOption) (rsp *ufspb.SchedulingUnit, err error)
	GetChromeOSDeviceData(ctx context.Context, req *ufsAPI.GetChromeOSDeviceDataRequest, opts ...grpc.CallOption) (rsp *ufspb.ChromeOSDeviceData, err error)
}

// CSAClient is a client that knows how to respond to the GetStableVersion RPC call.
type CSAClient interface {
	GetStableVersion(ctx context.Context, in *fleet.GetStableVersionRequest, opts ...grpc.CallOption) (*fleet.GetStableVersionResponse, error)
}

type tlwClient struct {
	csaClient CSAClient
	ufsClient UFSClient
	ssh       *sshClient
}

// New build new local TLW Access instance.
func New(ufs UFSClient, csa CSAClient) (tlw.Access, error) {
	ssh, err := NewSHHClient()
	if err != nil {
		return nil, err
	}
	c := &tlwClient{
		ufsClient: ufs,
		csaClient: csa,
		ssh:       ssh,
	}
	return c, nil
}

// Close closes all used resources.
func (c *tlwClient) Close() error {
	if c != nil {
		return c.ssh.Close()
	}
	return nil
}

// Ping the device related to resource name.
func (c *tlwClient) Ping(ctx context.Context, resourceName string) error {
	_, err := lookupHostAddress(resourceName)
	if err != nil {
		return errors.Annotate(err, "ping resource %q", resourceName).Err()
	}
	// verify ping 4 time for avoid flakiness
	return ping(resourceName, 4)
}

// Execute command on the device related to resource name.
func (c *tlwClient) Run(ctx context.Context, resourceName, command string) *tlw.RunResult {
	host := net.JoinHostPort(resourceName, strconv.Itoa(22))
	return c.ssh.Run(host, command)
}

// Execute command on servo related to resource name.
// Commands will be run against servod on servo-host.
func (c *tlwClient) CallServod(ctx context.Context, resourceName, command string) *tls.CallServoResponse {
	log.Printf("Started servod")
	d, err := c.GetDut(ctx, resourceName)
	if err != nil {
		return &tls.CallServoResponse{
			Value: &xmlrpc.Value{
				ScalarOneof: &xmlrpc.Value_String_{
					String_: errors.Annotate(err, "Call servod").Err().Error(),
				},
			},
			Fault: true,
		}
	}
	log.Printf("We have servod host")
	if err = c.ssh.restartServod(ctx, d); err != nil {
		return &tls.CallServoResponse{
			Value: &xmlrpc.Value{
				ScalarOneof: &xmlrpc.Value_String_{
					String_: err.Error(),
				},
			},
			Fault: true,
		}
	}
	res, err := c.ssh.tunnel(ctx)
	if err != nil {
		return &tls.CallServoResponse{
			Value: &xmlrpc.Value{
				ScalarOneof: &xmlrpc.Value_String_{
					String_: err.Error() + "===" + "Not Implemented",
				},
			},
			Fault: true,
		}
	}
	return res
}

// Copy file to destination device from local.
func (c *tlwClient) CopyFileTo(ctx context.Context, req *tlw.CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Copy file from destination device to local.
func (c *tlwClient) CopyFileFrom(ctx context.Context, req *tlw.CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Copy directory to destination device from local, recursively.
func (c *tlwClient) CopyDirectoryTo(ctx context.Context, req *tlw.CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Copy directory from destination device to local, recursively.
func (c *tlwClient) CopyDirectoryFrom(ctx context.Context, req *tlw.CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Manage power supply for requested.
func (c *tlwClient) SetPowerSupply(ctx context.Context, req *tlw.SetPowerSupplyRequest) *tlw.SetPowerSupplyResponse {
	return &tlw.SetPowerSupplyResponse{
		Status: tlw.PowerSupplyResponseStatusError,
		// Error details
		Reason: "Not Implemented",
	}
}

// Provide list of resources names related to target unit.
func (c *tlwClient) ListResourcesForUnit(ctx context.Context, name string) ([]string, error) {
	if name == "" {
		return nil, errors.Reason("List resources: unit name is expected").Err()
	}
	dd, err := c.ufsClient.GetChromeOSDeviceData(ctx, &ufsAPI.GetChromeOSDeviceDataRequest{
		Hostname: name,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			log.Printf("List resources %q: device not found.\n", name)
		} else {
			return nil, errors.Reason("List resources %q", name).Err()
		}
	} else if dd.GetLabConfig() == nil {
		return nil, errors.Reason("List resources %q: device data is empty", name).Err()
	} else {
		return []string{dd.GetLabConfig().GetName()}, nil
	}
	suName := ufsUtil.AddPrefix(ufsUtil.SchedulingUnitCollection, name)
	log.Printf("List resources %q: trying to find scheduling unit by name %q.\n", name, suName)
	su, err := c.ufsClient.GetSchedulingUnit(ctx, &ufsAPI.GetSchedulingUnitRequest{
		Name: suName,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, errors.Annotate(err, "List resources %q: record not found", name).Err()
		}
		return nil, errors.Annotate(err, "List resources %q", name).Err()
	}
	var resourceNames []string
	for _, hostname := range su.GetMachineLSEs() {
		resourceNames = append(resourceNames, hostname)
	}
	return resourceNames, nil
}

// Get DUT info per requested resource name from inventory.
func (c *tlwClient) GetDut(ctx context.Context, name string) (*tlw.Dut, error) {
	req := &ufsAPI.GetChromeOSDeviceDataRequest{Hostname: name}
	dd, err := c.ufsClient.GetChromeOSDeviceData(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, errors.Reason("Get DUT %q: not found", name).Err()
		}
		return nil, errors.Annotate(err, "Get DUT %q: not found", name).Err()
	} else if dd.GetLabConfig() == nil {
		return nil, errors.Reason("Get DUT %q: received empty data", name).Err()
	}
	d, err := dutinfo.ConvertDut(dd)
	return d, errors.Annotate(err, "Get DUT %q", name).Err()
}

// Update DUT info into inventory.
func (c *tlwClient) UpdateDut(ctx context.Context, dut *tlw.Dut) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}
