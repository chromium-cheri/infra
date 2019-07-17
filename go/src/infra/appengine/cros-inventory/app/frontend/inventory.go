// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package frontend

import (
	"go.chromium.org/luci/grpc/grpcutil"
	"golang.org/x/net/context"

	"infra/appengine/cros-inventory/api"
)

// InventoryServerImpl implements service interfaces.
type InventoryServerImpl struct {
}

// AddDuts add duts to inventory.
func (is *InventoryServerImpl) AddDuts(ctx context.Context, req *api.AddDutsRequest) (resp *api.AddDutsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	return &api.AddDutsResponse{}, nil
}

// DeleteDuts delete duts from inventory.
func (is *InventoryServerImpl) DeleteDuts(ctx context.Context, req *api.DeleteDutsRequest) (resp *api.DeleteDutsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	return &api.DeleteDutsResponse{}, nil
}

// UpdateDuts update duts in inventory.
func (is *InventoryServerImpl) UpdateDuts(ctx context.Context, req *api.UpdateDutsRequest) (resp *api.UpdateDutsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	return &api.UpdateDutsResponse{}, nil
}

// GetDuts retrieve duts in inventory.
func (is *InventoryServerImpl) GetDuts(ctx context.Context, req *api.GetDutsRequest) (resp *api.GetDutsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	return &api.GetDutsResponse{}, nil
}

// Sync lab configs from git inventory in admin service.
func (is *InventoryServerImpl) Sync(ctx context.Context, req *api.SyncRequest) (resp *api.SyncResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	return &api.SyncResponse{}, nil
}
