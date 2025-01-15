// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"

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
	labels, err := controller.GetDeviceLabels(ctx, req.Hostname)
	if err != nil {
		return nil, err
	}
	return &ufsAPI.GetDeviceLabelsResponse{Labels: labels}, nil
}

func (*FleetServerImpl) ListDeviceLabels(ctx context.Context, req *ufsAPI.ListDeviceLabelsRequest) (rsp *ufsAPI.ListDeviceLabelsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	ns := util.GetNamespaceFromCtx(ctx)
	logging.Infof(ctx, "querying namespace %q", ns)
	labelsList := make([]*ufspb.DeviceLabels, 0)
	pageToken := ""
	for {
		protos, pageToken, err := controller.ListDeviceLabels(ctx, util.MaxPageSize, pageToken, "", false)
		if err != nil {
			return nil, err
		}
		labelsList = append(labelsList, protos...)
		if pageToken == "" {
			break
		}
	}
	return &ufsAPI.ListDeviceLabelsResponse{Labels: labelsList}, nil
}
