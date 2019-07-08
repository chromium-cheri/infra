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
	"go.chromium.org/chromiumos/infra/proto/go/lab"
	"net/http"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/appengine/cros-inventory/api"
	"infra/appengine/cros-inventory/app/config"
	"infra/appengine/cros-inventory/app/client/datastore"
	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/libs/skylab/inventory"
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

// UpdateDeviceConfig update device configs for all DUTs in inventory.
func (is *InventoryServerImpl) UpdateDeviceConfig(ctx context.Context, req *api.UpdateDeviceConfigRequest) (resp *api.UpdateDeviceConfigResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	logging.Infof(ctx, "inventory source %r", req.InventorySource)
	if req.InventorySource != api.InventorySource_INVENTORY_GIT {
		logging.Infof(ctx, "invalid settings")
		return nil, status.Error(codes.InvalidArgument, "only inventory based on git is supported now")
	}
	// This app is authorized to make API calls to crosskylabadmin service.
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get RPC transport").Err()
	}
	prpcClient := &prpc.Client{
		C:    &http.Client{Transport: t},
		Host: config.Get(ctx).AdminService.Host,
	}
	ic := fleet.NewInventoryPRPCClient(prpcClient)
	hostname := "chromeos1-row4-rack11-host1"
	dutInfo, err := ic.GetDutInfo(ctx, &fleet.GetDutInfoRequest{Hostname: hostname})
	if err != nil {
		return nil, errors.Annotate(err, "cannot get dut info for %s", hostname).Err()
	}
	var dut inventory.DeviceUnderTest
	if err := proto.Unmarshal(dutInfo.Spec, &dut); err != nil {
		return nil, errors.Annotate(err, "get dutinfo for %s", hostname).Err()
	}
	c := dut.GetCommon()
	logging.Infof(ctx, "successfully get host %s (board: %s)", c.GetHostname(), c.GetLabels().GetBoard())
	return &api.UpdateDeviceConfigResponse{}, nil
}

// Sync lab configs from git inventory in admin service.
func (is *InventoryServerImpl) Sync(ctx context.Context, req *api.SyncRequest) (resp *api.SyncResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	// This app is authorized to make API calls to crosskylabadmin service.
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get RPC transport").Err()
	}
	prpcClient := &prpc.Client{
		C:    &http.Client{Transport: t},
		Host: config.Get(ctx).AdminService.Host,
	}
	ic := fleet.NewInventoryPRPCClient(prpcClient)
	dutInfo, err := ic.GetAllDutInfo(ctx, &fleet.GetAllDutInfoRequest{})
	if err != nil {
		return nil, errors.Annotate(err, "cannot get all dut info").Err()
	}

	var dut inventory.DeviceUnderTest
	labConfigs := make([]*lab.DeviceUnderTest, 0, len(dutInfo.Specs))
	for _, s := range dutInfo.Specs {
		if err := proto.Unmarshal(s, &dut); err != nil {
			logging.Infof(ctx, "fail to unmarshal dut %v: %s", s, err.Error())
			continue
		}
		c := dut.GetCommon()
		logging.Infof(ctx, "successfully unmarshal host %s", c.GetHostname())
		lc, err := InventoryToLabConfig(&dut)
		if err != nil {
			logging.Infof(ctx, "fail to extract lab config: %s", err.Error())
			continue
		}
		labConfigs = append(labConfigs, lc)
	}
	r, err := datastore.AddOrUpdateDevices(ctx, labConfigs)
	if err != nil {
		return nil, err
	}
	return &api.SyncResponse{}, nil
}