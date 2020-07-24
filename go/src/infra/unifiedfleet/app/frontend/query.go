// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"go.chromium.org/luci/grpc/grpcutil"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	"infra/unifiedfleet/app/controller"
)

// QueryResourceByPropertyName queries a resource/entity table
func (fs *FleetServerImpl) QueryResourceByPropertyName(ctx context.Context, req *ufsAPI.QueryResourceByPropertyNameRequest) (rsp *ufsAPI.QueryResourceByPropertyNameResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	if err := req.Validate(); err != nil {
		return nil, err
	}
	response := &ufsAPI.QueryResourceByPropertyNameResponse{}
	switch req.GetResourceName() {
	case ufsAPI.MachineResource:
		machines, err := controller.QueryMachineByPropertyName(ctx, req.PropertyMap, req.KeysOnly)
		if err != nil {
			return nil, err
		}
		response.Result = &ufsAPI.QueryResourceByPropertyNameResponse_MachineResult{
			MachineResult: &ufsAPI.MachineResult{
				Machines: machines,
			},
		}
	case ufsAPI.HostResource:
		machineLSEs, err := controller.QueryMachineLSEByPropertyName(ctx, req.PropertyMap, req.KeysOnly)
		if err != nil {
			return nil, err
		}
		response.Result = &ufsAPI.QueryResourceByPropertyNameResponse_MachineLSEResult{
			MachineLSEResult: &ufsAPI.MachineLSEResult{
				MachineLSEs: machineLSEs,
			},
		}
	default:
		return nil, status.Errorf(codes.InvalidArgument, ufsAPI.ResourceName)
	}
	return response, nil
}
