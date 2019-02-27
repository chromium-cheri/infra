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
	"infra/appengine/crosskylabadmin/app/clients"
	"infra/appengine/crosskylabadmin/app/config"
	"infra/appengine/crosskylabadmin/app/frontend/internal/datastore/deploy"
	"infra/appengine/crosskylabadmin/app/frontend/internal/gitstore"
	"infra/appengine/crosskylabadmin/app/frontend/internal/swarming"
	"infra/appengine/crosskylabadmin/app/frontend/internal/worker"
	"infra/libs/skylab/inventory"
)

const (
	// deploy task for a new DUT may be delayed while the newly updated inventory
	// information propagates to Swarming.
	deployTaskExpirationSecs = 5 * 60
	// deploy tasks often download an image, install firmware and test image.
	deployTaskExecutionTimeoutSecs = 60 * 60
	// Should be the same, or higher priority than other admin tasks.
	deployTaskDefaultPriority = 30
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

	return nil, status.Errorf(codes.Unimplemented, "not reached")
}

// RedeployDut implements the method from fleet.InventoryServer interface.
func (*ServerImpl) RedeployDut(ctx context.Context, req *fleet.RedeployDutRequest) (*fleet.RedeployDutResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "redeploy dut: not implemented yet")
}

// GetDeploymentStatus implements the method from fleet.InventoryServer interface.
func (is *ServerImpl) GetDeploymentStatus(ctx context.Context, req *fleet.GetDeploymentStatusRequest) (resp *fleet.GetDeploymentStatusResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}

	s, err := getCachedDeploymentStatus(ctx, req.DeploymentId)
	if err != nil {
		return nil, err
	}

	if !s.IsFinal {
		if err = is.refreshDeploymentStatus(ctx, req.DeploymentId, s); err != nil {
			return nil, err
		}
	}
	return toGetDeploymentStatusResponse(ctx, s), nil
}

// DeleteDut implements the method from fleet.InventoryServer interface.
func (*ServerImpl) DeleteDut(ctx context.Context, req *fleet.DeleteDutRequest) (*fleet.DeleteDutResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "deploy dut: not implemented yet")
}

func (is *ServerImpl) doDeployDut(ctx context.Context, nd *inventory.CommonDeviceSpecs) (string, error) {
	var ds deploy.Status

	s, err := is.newStore(ctx)
	if err != nil {
		return "", errors.Annotate(err, "deploy dut").Err()
	}
	sc, err := is.newSwarmingClient(ctx, config.Get(ctx).Swarming.Host)
	if err != nil {
		return "", errors.Annotate(err, "deploy dut").Err()
	}

	ds.ChangeURL, err = addNewDutToInventory(ctx, s, nd)
	if err != nil {
		return "", errors.Annotate(err, "deploy dut").Err()
	}
	ds.Status = fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_IN_PROGRESS

	id, err := deploy.PutStatus(ctx, &ds)
	if err != nil {
		return "", errors.Annotate(err, "deploy dut").Err()
	}

	tid, err := scheduleDeployTask(ctx, sc, nd.GetId())
	if err != nil {
		markDeployFailed(ctx, id)
		return "", errors.Annotate(err, "deploy dut").Err()
	}
	ds.TaskID = tid
	if err := deploy.UpdateStatus(ctx, id, &ds); err != nil {
		markDeployFailed(ctx, id)
		return "", errors.Annotate(err, "deploy dut").Err()
	}
	return id, nil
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
		// TODO(crbug/929776) Set needs_deploy to True to mark DUTs that need to go
		// through deployment before use.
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

func (is *ServerImpl) refreshDeploymentStatus(ctx context.Context, deploymentID string, s *deploy.Status) error {
	sc, err := is.newSwarmingClient(ctx, config.Get(ctx).Swarming.Host)
	if err != nil {
		return errors.Annotate(err, "refresh deployment status").Err()
	}

	if s.TaskID == "" {
		markDeployFailed(ctx, deploymentID)
		return nil
	}

	tr, err := sc.GetTaskResult(ctx, s.TaskID)
	if err != nil {
		return errors.Annotate(err, "refresh deployment status").Err()
	}
	switch tr.State {
	case "COMPLETED":
		s.Status = fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_SUCCEEDED
		s.IsFinal = true
	case "PENDING", "RUNNING":
		s.Status = fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_IN_PROGRESS
	default:
		s.Status = fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_FAILED
		s.IsFinal = true
	}
	return deploy.UpdateStatus(ctx, deploymentID, s)
}

func scheduleDeployTask(ctx context.Context, sc clients.SwarmingClient, dutID string) (string, error) {
	tags := swarming.AddCommonTags(ctx, fmt.Sprintf("deploy_task:%s", dutID))
	// TODO(crbug/929776) Use the admin_deploy task, once it's available.
	//
	// TODO(crbug/929776) Once the needs_deploy lable is added, target that
	// dimension in the task to ensure that updated inventory information has
	// propagated to Swarming before the deploy task executes.
	at := worker.AdminTaskForType(ctx, fleet.TaskType_Repair)
	tags = append(tags, at.Tags...)
	return sc.CreateTask(ctx, at.Name, swarming.SetCommonTaskArgs(ctx, &clients.SwarmingCreateTaskArgs{
		Cmd:                  at.Cmd,
		DutID:                dutID,
		ExecutionTimeoutSecs: deployTaskExecutionTimeoutSecs,
		ExpirationSecs:       deployTaskExpirationSecs,
		Priority:             deployTaskDefaultPriority,
		Tags:                 tags,
	}))
}

// markDeployFailed marks a deploy attempt failed in the datastore.
//
// Any errors are logged and ignored.
func markDeployFailed(ctx context.Context, id string) {
	var err error
	defer func() {
		if err == nil {
			return
		}
		err = errors.Annotate(err, "mark deploy failed").Err()
		errors.Log(ctx, err)
	}()

	var s *deploy.Status
	if s, err = deploy.GetStatus(ctx, id); err != nil {
		return
	}
	s.Status = fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_FAILED
	s.IsFinal = true
	err = deploy.UpdateStatus(ctx, id, s)
}

func getCachedDeploymentStatus(ctx context.Context, id string) (*deploy.Status, error) {
	s, err := deploy.GetStatus(ctx, id)
	if err != nil {
		return nil, errors.Annotate(err, "get cached deployment status").Err()
	}
	return s, nil
}

func toGetDeploymentStatusResponse(ctx context.Context, s *deploy.Status) *fleet.GetDeploymentStatusResponse {
	return &fleet.GetDeploymentStatusResponse{
		Status:    s.Status,
		ChangeUrl: s.ChangeURL,
		TaskUrl:   swarming.URLForTask(ctx, s.TaskID),
	}
}
