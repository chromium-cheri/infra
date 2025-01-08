// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	grpcStatus "google.golang.org/grpc/status"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"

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
	var labels *ufspb.DeviceLabels
	if ns == util.BrowserNamespace {
		labels, err = getChromeBrowserLabels(ctx, req.Hostname)
	} else {
		labels, err = getChromeOSLabels(ctx, req.Hostname)
	}
	if err != nil {
		return nil, err
	}
	return &ufsAPI.GetDeviceLabelsResponse{Labels: labels}, nil
}

func (*FleetServerImpl) ListDeviceLabels(ctx context.Context, req *ufsAPI.ListDeviceLabelsRequest) (rsp *ufsAPI.ListDeviceLabelsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	return nil, errors.New("ListDeviceLabels not implemented")
}

func getChromeBrowserLabels(ctx context.Context, hostname string) (*ufspb.DeviceLabels, error) {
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
		return vm.GetLabels(), nil
	}
	return lse.GetLabels(), nil
}

func getChromeOSLabels(ctx context.Context, hostname string) (*ufspb.DeviceLabels, error) {
	// Find LSE for hostname/asset tag
	lse, err := controller.GetMachineLSE(ctx, hostname)
	if err != nil {
		// Try to query and return SchedulingUnit if failed to fetch lse
		su, err := controller.GetSchedulingUnit(ctx, hostname)
		if err != nil {
			return nil, grpcStatus.Error(codes.NotFound, "no valid device found")
		}
		if su == nil {
			return nil, fmt.Errorf("failed to get scheduling unit for %s", hostname)
		}
		return su.GetLabels(), nil
	}
	return lse.GetLabels(), nil
}
