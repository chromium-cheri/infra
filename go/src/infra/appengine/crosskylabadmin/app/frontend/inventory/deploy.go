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

package inventory

import (
	"fmt"

	"github.com/golang/protobuf/proto"
	"github.com/google/uuid"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/retry"
	"go.chromium.org/luci/grpc/grpcutil"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/frontend/internal/gitstore"
	"infra/libs/skylab/inventory"
)

// DeployDut implements the method from fleet.InventoryServer interface.
func (is *ServerImpl) DeployDut(ctx context.Context, req *fleet.DeployDutRequest) (resp *fleet.DeployDutResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	if req.Actions.StageImageToUsb {
		return nil, status.Errorf(codes.Unimplemented, "action stage_image_to_usb not yet implemented")
	}
	if req.Actions.InstallFirmware {
		return nil, status.Errorf(codes.Unimplemented, "action install_firmware not yet implemented")
	}
	if req.Actions.InstallTestImage {
		return nil, status.Errorf(codes.Unimplemented, "action install_test_image not yet implemented")
	}

	var nd *inventory.CommonDeviceSpecs
	if err := proto.Unmarshal(req.GetNewSpecs(), nd); err != nil {
		return nil, errors.Annotate(err, "invalid new_specs").Err()
	}
	if nd.GetId() != "" {
		return nil, status.Errorf(codes.InvalidArgument, "DUT ID set in new_specs")
	}
	if nd.GetHostname() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "DUT hostname not set in new_specs")
	}

	s, err := is.newStore(ctx)
	if err != nil {
		return nil, err
	}
	changeURL, err := addNewDutToInventory(ctx, s, nd)
	if err != nil {
		return nil, err
	}

	_ = changeURL
	return nil, status.Errorf(codes.Unimplemented, "not reached")
}

// RedeployDut implements the method from fleet.InventoryServer interface.
func (*ServerImpl) RedeployDut(ctx context.Context, req *fleet.RedeployDutRequest) (*fleet.RedeployDutResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "redeploy dut: not implemented yet")
}

// GetDeploymentStatus implements the method from fleet.InventoryServer interface.
func (*ServerImpl) GetDeploymentStatus(ctx context.Context, req *fleet.GetDeploymentStatusRequest) (*fleet.GetDeploymentStatusResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "get deployment status: not implemented yet")
}

// DeleteDut implements the method from fleet.InventoryServer interface.
func (*ServerImpl) DeleteDut(ctx context.Context, req *fleet.DeleteDutRequest) (*fleet.DeleteDutResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "deploy dut: not implemented yet")
}

func addNewDutToInventory(ctx context.Context, s *gitstore.InventoryStore, nd *inventory.CommonDeviceSpecs) (string, error) {
	var respURL string
	f := func() error {
		if err := s.Refresh(ctx); err != nil {
			return errors.Annotate(err, "add new dut to inventory").Err()
		}

		hostname := nd.GetHostname()
		m := mapHostnameToDUTs(s.Lab.Duts)
		if _, ok := m[hostname]; ok {
			return errors.Reason("dut with hostname %s already exists", hostname).Err()
		}

		id := uuid.New().String()
		nd.Id = &id
		s.Lab.Duts = append(s.Lab.Duts, &inventory.DeviceUnderTest{
			Common: nd,
		})

		if _, err := assignDutToDrone(ctx, s.Infrastructure, m, &fleet.AssignDutsToDronesRequest_Item{DutId: id}); err != nil {
			return errors.Annotate(err, "add new dut to inventory").Err()
		}

		url, err := s.Commit(ctx, fmt.Sprintf("Add new DUT %s", hostname))
		if err != nil {
			return errors.Annotate(err, "add new dut to inventory").Err()
		}
		respURL = url
		return nil
	}

	err := retry.Retry(ctx, transientErrorRetries(), f, retry.LogCallback(ctx, "addNewDutToInventory"))
	return respURL, err
}
