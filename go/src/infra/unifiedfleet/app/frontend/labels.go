// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"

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
	labels, err := controller.GetDeviceLabels(ctx, req.Hostname)
	if err != nil {
		return nil, err
	}
	// https://aip.dev/122 - as per AIP guideline
	labels.Name = util.AddPrefix(util.DeviceLabelsCollection, labels.Name)
	return &ufsAPI.GetDeviceLabelsResponse{Labels: labels}, nil
}

func (*FleetServerImpl) ListDeviceLabels(ctx context.Context, req *ufsAPI.ListDeviceLabelsRequest) (rsp *ufsAPI.ListDeviceLabelsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	ns := util.GetNamespaceFromCtx(ctx)
	logging.Infof(ctx, "querying namespace %q", ns)
	pageSize := util.GetPageSize(req.PageSize)
	result, nextPageToken, err := controller.ListDeviceLabels(ctx, pageSize, req.PageToken, "", false)
	if err != nil {
		return nil, err
	}
	// https://aip.dev/122 - as per AIP guideline
	for _, labels := range result {
		labels.Name = util.AddPrefix(util.DeviceLabelsCollection, labels.Name)
	}
	return &ufsAPI.ListDeviceLabelsResponse{
		Labels:        result,
		NextPageToken: nextPageToken,
	}, nil
}
