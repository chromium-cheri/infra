// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package localtlw provides local implementation of TLW Access.
package localtlw

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strconv"

	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cros/recovery/internal/localtlw/dutinfo"
	"infra/cros/recovery/internal/xmlrpc"
	"infra/cros/recovery/tlw"
	"infra/libs/sshpool"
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
	sshPool   *sshpool.Pool
	proxyPool *ProxyPool
}

// New build new local TLW Access instance.
func New(ufs UFSClient, csa CSAClient) (tlw.Access, error) {
	c := &tlwClient{
		ufsClient: ufs,
		csaClient: csa,
		sshPool:   sshpool.New(getSSHConfig()),
		proxyPool: NewProxyPool(),
	}
	return c, nil
}

// Close closes all used resources.
func (c *tlwClient) Close() error {
	err := c.sshPool.Close()
	if err != nil {
		return err
	}
	return c.proxyPool.Close()
}

// Ping performs ping by resource name.
func (c *tlwClient) Ping(ctx context.Context, req *tlw.PingRequest) error {
	count := req.Count
	if count < 1 {
		// Set 3 to avoid flakiness
		count = 3
	}
	return ping(req.Resource, count)
}

// Run executes command on device by SSH related to resource name.
func (c *tlwClient) Run(ctx context.Context, resourceName, command string) *tlw.RunResult {
	host := net.JoinHostPort(resourceName, strconv.Itoa(22))
	return runSSH(c.sshPool, host, command)
}

// CallServod executes a command on servod related to resource name.
// Commands will be run against servod on servo-host.
func (c *tlwClient) CallServod(ctx context.Context, req *tlw.CallServoRequest) *tlw.CallServoResponse {
	dd, err := c.getDut(ctx, req.Resource)
	if err != nil {
		return getFailCallServod(req.Resource, err)
	}
	getServodCMD := func() (string, error) {
		return dutinfo.GetServodCommand(dd, req.Options)
	}
	servoHostAddr, servodPort, err := dutinfo.GetServoAddrAndServodPort(dd)
	if err != nil {
		return getFailCallServod(req.Resource, err)
	}
	host := net.JoinHostPort(servoHostAddr, strconv.Itoa(22))
	sm := NewServodManager(host, servodPort, getServodCMD)
	if err = sm.prepare(c.sshPool); err != nil {
		return getFailCallServod(req.Resource, err)
	}
	p, err := c.proxyPool.GetProxy(c.sshPool, host, servodPort)
	if err != nil {
		return getFailCallServod(req.Resource, err)
	}
	res, err := callServod(ctx, p, req)
	if err != nil {
		return getFailCallServod(req.Resource, err)
	}
	return res
}

func getFailCallServod(resource string, err error) *tlw.CallServoResponse {
	v, err := xmlrpc.PackToXMLRPCValues(fmt.Sprintf("Call servod %q: %s", resource, err))
	return &tlw.CallServoResponse{
		Value: v[0],
		Fault: true,
	}
}

// CopyFileTo copies file to destination device from local.
func (c *tlwClient) CopyFileTo(ctx context.Context, req *tlw.CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "not implemented")
}

// CopyFileFrom copies file from destination device to local.
func (c *tlwClient) CopyFileFrom(ctx context.Context, req *tlw.CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "not implemented")
}

// CopyDirectoryTo copies directory to destination device from local, recursively.
func (c *tlwClient) CopyDirectoryTo(ctx context.Context, req *tlw.CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "not implemented")
}

// CopyDirectoryFrom copies directory from destination device to local, recursively.
func (c *tlwClient) CopyDirectoryFrom(ctx context.Context, req *tlw.CopyRequest) error {
	return status.Errorf(codes.Unimplemented, "not implemented")
}

// SetPowerSupply manages power supply for requested.
func (c *tlwClient) SetPowerSupply(ctx context.Context, req *tlw.SetPowerSupplyRequest) *tlw.SetPowerSupplyResponse {
	return &tlw.SetPowerSupplyResponse{
		Status: tlw.PowerSupplyResponseStatusError,
		// Error details
		Reason: "not implemented",
	}
}

// ListResourcesForUnit provides list of resources names related to target unit.
func (c *tlwClient) ListResourcesForUnit(ctx context.Context, name string) ([]string, error) {
	if name == "" {
		return nil, errors.Reason("list resources: unit name is expected").Err()
	}
	dd, err := c.ufsClient.GetChromeOSDeviceData(ctx, &ufsAPI.GetChromeOSDeviceDataRequest{
		Hostname: name,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			log.Printf("list resources %q: record not found.\n", name)
		} else {
			return nil, errors.Reason("list resources %q", name).Err()
		}
	} else if dd.GetLabConfig() == nil {
		return nil, errors.Reason("list resources %q: device data is empty", name).Err()
	} else {
		return []string{dd.GetLabConfig().GetName()}, nil
	}
	suName := ufsUtil.AddPrefix(ufsUtil.SchedulingUnitCollection, name)
	log.Printf("list resources %q: trying to find scheduling unit by name %q.\n", name, suName)
	su, err := c.ufsClient.GetSchedulingUnit(ctx, &ufsAPI.GetSchedulingUnitRequest{
		Name: suName,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, errors.Annotate(err, "list resources %q: record not found", name).Err()
		}
		return nil, errors.Annotate(err, "list resources %q", name).Err()
	}
	var resourceNames []string
	for _, hostname := range su.GetMachineLSEs() {
		resourceNames = append(resourceNames, hostname)
	}
	return resourceNames, nil
}

// GetDut provides DUT info per requested resource name from inventory.
func (c *tlwClient) GetDut(ctx context.Context, name string) (*tlw.Dut, error) {
	dd, err := c.getDut(ctx, name)
	if err != nil {
		return nil, errors.Annotate(err, "get DUT %q", name).Err()
	}
	dut, err := dutinfo.ConvertDut(dd)
	printAsJson("DUT", dut)
	return dut, errors.Annotate(err, "get DUT %q", name).Err()
}

// getDut gets and convert inventory devices to local representation of DUT info.
func (c *tlwClient) getDut(ctx context.Context, name string) (*ufspb.ChromeOSDeviceData, error) {
	req := &ufsAPI.GetChromeOSDeviceDataRequest{Hostname: name}
	dd, err := c.ufsClient.GetChromeOSDeviceData(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, errors.Reason("get DUT %q: record not found", name).Err()
		}
		return nil, errors.Annotate(err, "get DUT %q", name).Err()
	} else if dd.GetLabConfig() == nil {
		return nil, errors.Reason("get DUT %q: received empty data", name).Err()
	}
	return dd, nil
}

// UpdateDut updates DUT info into inventory.
func (c *tlwClient) UpdateDut(ctx context.Context, dut *tlw.Dut) error {
	return status.Errorf(codes.Unimplemented, "not implemented")
}

// help function to print json representation of the struct
func printAsJson(name string, d interface{}) {
	if d != nil {
		s, _ := json.MarshalIndent(d, "", "\t")
		log.Printf("%s: %s\n", name, s)
	}
}
