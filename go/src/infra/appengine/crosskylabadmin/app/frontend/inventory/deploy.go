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
	"go.chromium.org/luci/common/logging"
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

	if err = req.Validate(); err != nil {
		return nil, err
	}
	if err = validateActionsRequested(req.Actions); err != nil {
		return nil, err
	}

	var specs inventory.CommonDeviceSpecs
	if err = parseDeployDUTSpecs(req, &specs); err != nil {
		return nil, err
	}

	s, err := is.newStore(ctx)
	if err != nil {
		return nil, err
	}
	sc, err := is.newSwarmingClient(ctx, config.Get(ctx).Swarming.Host)
	if err != nil {
		return nil, err
	}

	attemptID, err := initDeployStatus(ctx)
	if err != nil {
		return nil, err
	}
	ds := initiateNewDeploy(ctx, s, sc, attemptID, &specs)
	updateDeployStatusIgnoringErrors(ctx, attemptID, ds)
	return &fleet.DeployDutResponse{DeploymentId: attemptID}, nil
}

// RedeployDut implements the method from fleet.InventoryServer interface.
func (is *ServerImpl) RedeployDut(ctx context.Context, req *fleet.RedeployDutRequest) (resp *fleet.RedeployDutResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	if err = req.Validate(); err != nil {
		return nil, err
	}
	if err = validateActionsRequested(req.Actions); err != nil {
		return nil, err
	}

	var oldSpecs, newSpecs inventory.CommonDeviceSpecs
	if err = parseRedeployDUTSpecs(req, &oldSpecs, &newSpecs); err != nil {
		return nil, err
	}

	s, err := is.newStore(ctx)
	if err != nil {
		return nil, err
	}
	sc, err := is.newSwarmingClient(ctx, config.Get(ctx).Swarming.Host)
	if err != nil {
		return nil, err
	}

	attemptID, err := initDeployStatus(ctx)
	if err != nil {
		return nil, err
	}
	ds := initiateRedeploy(ctx, s, sc, attemptID, &oldSpecs, &newSpecs)
	updateDeployStatusIgnoringErrors(ctx, attemptID, ds)
	return &fleet.RedeployDutResponse{DeploymentId: attemptID}, nil
}

// GetDeploymentStatus implements the method from fleet.InventoryServer interface.
func (is *ServerImpl) GetDeploymentStatus(ctx context.Context, req *fleet.GetDeploymentStatusRequest) (resp *fleet.GetDeploymentStatusResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	if err = req.Validate(); err != nil {
		return nil, err
	}

	sc, err := is.newSwarmingClient(ctx, config.Get(ctx).Swarming.Host)
	if err != nil {
		return nil, err
	}

	ds, err := deploy.GetStatus(ctx, req.DeploymentId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "no deployment attempt with ID %s", req.DeploymentId)
	}
	if !ds.IsFinal {
		if err = refreshDeployStatus(ctx, sc, ds); err != nil {
			return nil, err
		}
		if err := deploy.UpdateStatus(ctx, req.DeploymentId, ds); err != nil {
			return nil, err
		}
	}
	return &fleet.GetDeploymentStatusResponse{
		Status:    ds.Status,
		ChangeUrl: ds.ChangeURL,
		TaskUrl:   swarming.URLForTask(ctx, ds.TaskID),
	}, nil
}

// DeleteDut implements the method from fleet.InventoryServer interface.
func (is *ServerImpl) DeleteDut(ctx context.Context, req *fleet.DeleteDutRequest) (resp *fleet.DeleteDutResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	if err = req.Validate(); err != nil {
		return nil, err
	}

	s, err := is.newStore(ctx)
	if err != nil {
		return nil, err
	}

	var changeURL string
	f := func() error {
		if err := s.Refresh(ctx); err != nil {
			return err
		}
		if !removeDUTWithID(s.Lab.Duts, req.DutId) {
			return status.Errorf(codes.NotFound, "no dut with ID %s", req.DutId)
		}
		url, err := s.Commit(ctx, fmt.Sprintf("Add new DUT with ID %s", req.DutId))
		if err != nil {
			return err
		}
		changeURL = url
		return nil
	}

	if err = retry.Retry(ctx, transientErrorRetries(), f, retry.LogCallback(ctx, "DeleteDut")); err != nil {
		return nil, err
	}
	return &fleet.DeleteDutResponse{ChangeUrl: changeURL}, nil
}

func validateActionsRequested(a *fleet.DutDeploymentActions) error {
	if a.StageImageToUsb {
		return status.Errorf(codes.Unimplemented, "action stage_image_to_usb not yet implemented")
	}
	if a.InstallFirmware {
		return status.Errorf(codes.Unimplemented, "action install_firmware not yet implemented")
	}
	if a.InstallTestImage {
		return status.Errorf(codes.Unimplemented, "action install_test_image not yet implemented")
	}
	return nil
}

// parse specs from req into specs
func parseDeployDUTSpecs(req *fleet.DeployDutRequest, specs *inventory.CommonDeviceSpecs) error {
	if err := proto.Unmarshal(req.GetNewSpecs(), specs); err != nil {
		return status.Errorf(codes.InvalidArgument, "invalid new_specs")
	}
	if specs.GetId() != "" {
		return status.Errorf(codes.InvalidArgument, "DUT ID set in new_specs")
	}
	if specs.GetHostname() == "" {
		return status.Errorf(codes.InvalidArgument, "DUT hostname not set in new_specs")
	}
	return nil
}

// parse specs from req into oldSpecs and newSpecs
func parseRedeployDUTSpecs(req *fleet.RedeployDutRequest, oldSpecs, newSpecs *inventory.CommonDeviceSpecs) error {
	if req.GetNewSpecs() != nil {
		if err := proto.Unmarshal(req.GetNewSpecs(), newSpecs); err != nil {
			return status.Errorf(codes.InvalidArgument, "invalid new_specs")
		}
		if newSpecs.GetId() == "" {
			return status.Errorf(codes.InvalidArgument, "no DUT ID in new_specs")
		}
		if err := proto.Unmarshal(req.GetOldSpecs(), oldSpecs); err != nil {
			return status.Errorf(codes.InvalidArgument, "invalid old_specs")
		}
		if oldSpecs.GetId() != newSpecs.GetId() {
			return status.Errorf(codes.InvalidArgument, "DUT ID different in old_specs and new_specs")
		}
	}
	return nil
}

// initDeployStatus initializes a deploy.Status for a new deploy attempt.
func initDeployStatus(ctx context.Context) (string, error) {
	aid, err := deploy.PutStatus(ctx, &deploy.Status{
		Status: fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_FAILED,
		Reason: "unknown",
	})
	if err != nil {
		return "", errors.Annotate(err, "start deployment attempt").Err()
	}
	return aid, nil
}

// initiateNewDeploy initiates a new DUT deploy attempt.
//
// Errors are communicated via returned deploy.Status
func initiateNewDeploy(ctx context.Context, s *gitstore.InventoryStore, sc clients.SwarmingClient, attemptID string, nd *inventory.CommonDeviceSpecs) *deploy.Status {
	var err error
	ds := &deploy.Status{Status: fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_IN_PROGRESS}
	ds.ChangeURL, err = addNewDutToInventory(ctx, s, nd)
	if err != nil {
		failDeployStatus(ds, "failed to add new DUT to inventory")
		return ds
	}
	ds.TaskID, err = scheduleDeployTask(ctx, sc, nd.GetId())
	if err != nil {
		failDeployStatus(ds, "failed to create deploy task")
		return ds
	}
	return ds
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
		// TODO(crbug/929776) DUTs under deployment are not marked specially in the
		// inventory yet. This causes two problems:
		// - Another admin task (say repair) may get scheduled on the new bot
		//   before the deploy task we create.
		// - If the deploy task fails, the DUT will still enter the fleet, but may
		//   not be ready for use.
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

func scheduleDeployTask(ctx context.Context, sc clients.SwarmingClient, dutID string) (string, error) {
	tags := swarming.AddCommonTags(ctx, fmt.Sprintf("deploy_task:%s", dutID))
	// TODO(crbug/929776) This should actually be a admin_deploy task that runs
	// additional DUT preparation steps before running repair.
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

// initiateRedeploy initiates a DUT redeploy attempt.
//
// Errors are communicated via returned deploy.Status
func initiateRedeploy(ctx context.Context, s *gitstore.InventoryStore, sc clients.SwarmingClient, attemptID string, oldSpecs, newSpecs *inventory.CommonDeviceSpecs) *deploy.Status {
	var err error
	ds := &deploy.Status{Status: fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_IN_PROGRESS}
	ds.ChangeURL, err = updateDUTInventory(ctx, s, oldSpecs, newSpecs)
	if err != nil {
		failDeployStatus(ds, "failed to add new DUT to inventory")
		return ds
	}
	ds.TaskID, err = scheduleDeployTask(ctx, sc, oldSpecs.GetId())
	if err != nil {
		failDeployStatus(ds, "failed to create deploy task")
		return ds
	}
	return ds
}

func updateDUTInventory(ctx context.Context, s *gitstore.InventoryStore, oldSpecs, newSpecs *inventory.CommonDeviceSpecs) (string, error) {
	var respURL string
	f := func() error {
		if err := s.Refresh(ctx); err != nil {
			return errors.Annotate(err, "add new dut to inventory").Err()
		}

		dut, exists := getDUTByID(s.Lab, oldSpecs.GetId())
		if !exists {
			return status.Errorf(codes.NotFound, "no DUT with ID %s", oldSpecs.GetId())
		}

		// TODO(crbug/929776) DUTs under deployment are not marked specially in the
		// inventory yet. This causes two problems:
		// - Another admin task (say repair) may get scheduled on the new bot
		//   before the deploy task we create.
		// - If the deploy task fails, the DUT will still enter the fleet, but may
		//   not be ready for use.

		// Figure out how to do 3-way merge, update dut
		_ = dut

		url, err := s.Commit(ctx, fmt.Sprintf("Redeploy DUT %s", oldSpecs.GetHostname()))
		if err != nil {
			return errors.Annotate(err, "update DUT inventory").Err()
		}
		respURL = url
		return nil
	}

	err := retry.Retry(ctx, transientErrorRetries(), f, retry.LogCallback(ctx, "updateDUTInventory"))
	return respURL, err
}

func refreshDeployStatus(ctx context.Context, sc clients.SwarmingClient, ds *deploy.Status) error {
	if ds.TaskID == "" {
		failDeployStatus(ds, "unknown deploy task ID")
		return nil
	}

	tr, err := sc.GetTaskResult(ctx, ds.TaskID)
	if err != nil {
		return errors.Annotate(err, "refresh deploy status").Err()
	}

	switch tr.State {
	case "COMPLETED":
		ds.Status = fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_SUCCEEDED
		ds.IsFinal = true
	case "PENDING", "RUNNING":
		ds.Status = fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_IN_PROGRESS
	default:
		failDeployStatus(ds, "deploy Skylab task failed")
	}
	return nil
}

func removeDUTWithID(duts []*inventory.DeviceUnderTest, id string) bool {
	for i, d := range duts {
		if d.GetCommon().GetId() == id {
			copy(duts[i:], duts[i+1:])
			duts[len(duts)-1] = nil
			duts = duts[:len(duts)-1]
			return true
		}
	}
	return false
}

// failDeployStatus updates ds to correspond to a failed deploy with the given
// reason.
func failDeployStatus(ds *deploy.Status, reason string) {
	ds.IsFinal = true
	ds.Status = fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_FAILED
	ds.Reason = reason
}

// updateDeployStatusIgnoringErrors updates the datastore cached deploy status.
//
// All errors are logged and ignored.
func updateDeployStatusIgnoringErrors(ctx context.Context, attemptID string, ds *deploy.Status) {
	if err := deploy.UpdateStatus(ctx, attemptID, ds); err != nil {
		logging.Errorf(ctx, "Failed to update status for deploy attempt %s to %s", attemptID, ds)
	}
}
