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
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/retry"
	"go.chromium.org/luci/grpc/grpcutil"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/frontend/inventory/internal/store"
	"infra/libs/skylab/inventory"
)

// DeployDut implements the method from fleet.InventoryServer interface.
func (is *ServerImpl) DeployDut(ctx context.Context, req *fleet.DeployDutRequest) (resp *fleet.DutDeploymentResponse, err error) {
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

	var nd *inventory.DeviceUnderTest
	if err := proto.Unmarshal(req.GetNewSpecs(), nd); err != nil {
		return nil, errors.Annotate(err, "invalid new_specs").Err()
	}

	s, err := is.newStore(ctx)
	if err != nil {
		return nil, err
	}
	change_url, err := addNewDutToInventory(ctx, s, nd)
	if err != nil {
		return nil, err
	}

	_ = change_url
	return nil, status.Errorf(codes.Unimplemented, "not reached")
}

func addNewDutToInventory(ctx context.Context, s *store.GitStore, nd *inventory.DeviceUnderTest) (url string, err error) {
	err = retry.Retry(
		ctx,
		transientErrorRetries(),
		func() error {
			var err error
			url, err = addNewDutToInventoryNoRetry(ctx, s, nd)
			return err
		},
		retry.LogCallback(ctx, "addNewDut"),
	)
	return url, err
}

func addNewDutToInventoryNoRetry(ctx context.Context, s *store.GitStore, nd *inventory.DeviceUnderTest) (string, error) {
	return "", errors.Reason("not implemented").Err()
}

// RedeployDut implements the method from fleet.InventoryServer interface.
func (*ServerImpl) RedeployDut(ctx context.Context, req *fleet.RedeployDutRequest) (*fleet.DutDeploymentResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "redeploy dut: not implemented yet")
}

// GetDeploymentStatus implements the method from fleet.InventoryServer interface.
func (*ServerImpl) GetDeploymentStatus(ctx context.Context, req *fleet.GetDeploymentStatusRequest) (*fleet.DutDeploymentResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "get deployment status: not implemented yet")
}

// DeleteDut implements the method from fleet.InventoryServer interface.
func (*ServerImpl) DeleteDut(ctx context.Context, req *fleet.DeleteDutRequest) (*fleet.DeleteDutResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "deploy dut: not implemented yet")
}
