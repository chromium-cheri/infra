// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	grpcStatus "google.golang.org/grpc/status"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"

	"infra/cros/dutstate"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	"infra/unifiedfleet/app/controller"
	"infra/unifiedfleet/app/util"
)

func (*FleetServerImpl) GetDeviceLabels(ctx context.Context, req *ufsAPI.GetDeviceLabelsRequest) (rsp *ufsAPI.GetDeviceLabelsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	req.Hostname = util.RemovePrefix(req.GetHostname())
	ns := util.GetNamespaceFromCtx(ctx)
	logging.Infof(ctx, "querying namespace %q", ns)
	if ns == util.BrowserNamespace {
		return getChromeBrowserLabels(ctx, req.Hostname)
	} else {
		return getChromeOSLabels(ctx, req.Hostname)
	}
}

func (*FleetServerImpl) ListDeviceLabels(ctx context.Context, req *ufsAPI.ListDeviceLabelsRequest) (rsp *ufsAPI.ListDeviceLabelsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	return nil, errors.New("ListDeviceLabels not implemented")
}

func getChromeBrowserLabels(ctx context.Context, hostname string) (rsp *ufsAPI.GetDeviceLabelsResponse, err error) {
	// Find LSE for hostname/asset tag
	lse, err := controller.GetMachineLSE(ctx, hostname)
	if err != nil {
		vm, err := controller.GetVM(ctx, hostname)
		if err != nil {
			return nil, grpcStatus.Error(codes.NotFound, "no valid device found")
		}
		if vm == nil {
			return nil, fmt.Errorf("failed to get vm for %s", hostname)
		}
		return getBrowserVMLabels(vm), nil
	}

	// Get data based on device type
	if lse.GetChromeBrowserMachineLse() != nil {
		return getBrowserHostLabels(lse), nil
	} else if lse.GetAttachedDeviceLse() != nil {
		return nil, errors.New("attacheddevice labels not implemented")
	}
	return nil, grpcStatus.Error(codes.NotFound, "no valid device found")
}

func getChromeOSLabels(ctx context.Context, hostname string) (rsp *ufsAPI.GetDeviceLabelsResponse, err error) {
	return nil, errors.New("getChromeOSLabels not implemented")
}

func getBrowserVMLabels(vm *ufspb.VM) *ufsAPI.GetDeviceLabelsResponse {
	state := dutstate.ConvertFromUFSState(vm.GetResourceState()).String()
	zone := vm.GetZone()
	return getBrowserLabelsResponse(vm.GetName(), state, zone)
}

func getBrowserHostLabels(lse *ufspb.MachineLSE) *ufsAPI.GetDeviceLabelsResponse {
	state := dutstate.ConvertFromUFSState(lse.GetResourceState()).String()
	zone := lse.GetZone()
	return getBrowserLabelsResponse(lse.GetName(), state, zone)
}

func getBrowserLabelsResponse(hostname, state, zone string) *ufsAPI.GetDeviceLabelsResponse {
	return &ufsAPI.GetDeviceLabelsResponse{
		DeviceLabels: &ufsAPI.DeviceLabels{
			Hostname: hostname,
			Labels: map[string]*ufsAPI.LabelValues{
				"ufs_state": {Value: []string{state}},
				// Duplicate state to dut_state to reuse analytics logic built for ChromeOS lab
				"dut_state": {Value: []string{state}},
				"ufs_zone":  {Value: []string{zone}},
			},
		},
	}
}
