// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"go.chromium.org/luci/grpc/grpcutil"
	"golang.org/x/net/context"

	ufsapi "infra/unifiedfleet/api/v1/rpc"
)

// QueryResourceByPropertyName queries a resource/entity table
func (fs *FleetServerImpl) QueryResourceByPropertyName(ctx context.Context, req *ufsapi.QueryResourceByPropertyNameRequest) (rsp *ufsapi.QueryResourceByPropertyNameResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	if err := req.Validate(); err != nil {
		return nil, err
	}
	return nil, nil
}
