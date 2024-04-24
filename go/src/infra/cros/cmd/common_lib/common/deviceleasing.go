// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"context"
	"fmt"
	"time"

	ufspb "infra/unifiedfleet/api/v1/models"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
	ufsutil "infra/unifiedfleet/app/util"

	"google.golang.org/grpc/metadata"

	buildbucketpb "go.chromium.org/luci/buildbucket/proto"

	schedukepb "go.chromium.org/chromiumos/config/go/test/scheduling"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/gcloud/googleoauth"
)

const (
	defaultPool             = "DUT_POOL_QUOTA"
	leasePriority           = 1
	leasesSchedulingAccount = "leases"
	leaseSchedulingWindow   = 2 * time.Hour
	pollingInterval         = 30 * time.Second
	schedukeTaskKey         = 1
)

// Abandon sends a cancellation request to Scheduke for the given device names,
// releasing all leased devices for the current user if no devices are
// specified.
func Abandon(ctx context.Context, flags *authcli.Flags, deviceNames []string) error {
	user, err := getUserEmail(ctx, flags)
	if err != nil {
		return err
	}

	sc, err := NewLocalSchedukeClient(ctx)
	if err != nil {
		return err
	}

	return sc.CancelTasks(nil, []string{user}, deviceNames)
}

// Info returns device information for the device with the given name.
func Info(ctx context.Context, deviceName string, flags *authcli.Flags, uc ufsapi.FleetClient) (*DeviceInfo, error) {
	info := &DeviceInfo{Name: deviceName}
	err := addDeviceInfo(ctx, info, uc)
	if err != nil {
		return nil, err
	}
	return info, nil
}

// Lease leases a device from Scheduke and returns information about the device,
// and a bool indicating whether full device information was retrieved.
func Lease(ctx context.Context, flags *authcli.Flags, dims map[string][]string, mins int64, uc ufsapi.FleetClient) (*LeaseInfo, bool, error) {
	deviceName, err := leaseDeviceFromScheduke(ctx, flags, dims, mins)
	if err != nil {
		return nil, false, err
	}
	info := &LeaseInfo{Device: &DeviceInfo{Name: deviceName}}
	// Swallow any UFS errors since the lease has been secured at this point.
	err = addDeviceInfo(ctx, info.Device, uc)
	fullInfoRetrieved := err == nil
	return info, fullInfoRetrieved, nil
}

// Leases retrieves device information for each in-flight lease for the current
// user, and a bool indicating whether full device information was retrieved.
func Leases(ctx context.Context, flags *authcli.Flags, uc ufsapi.FleetClient) ([]*LeaseInfo, bool, error) {
	leaseStates, err := listLeasesFromScheduke(ctx, flags)
	if err != nil {
		return nil, false, err
	}

	var info []*LeaseInfo
	fullInfoRetrieved := true
	for _, ls := range leaseStates {
		// Leases returned from listLeasesFromScheduke include still-pending leases;
		// we only want to return active ones here.
		if ls.State != schedukepb.TaskState_LAUNCHED {
			continue
		}
		li := &LeaseInfo{Device: &DeviceInfo{Name: ls.DeviceName}}
		// Swallow any UFS errors since at least the device name has been retrieved
		// at this point.
		err = addDeviceInfo(ctx, li.Device, uc)
		fullInfoRetrieved = fullInfoRetrieved && (err == nil)
		info = append(info, li)
	}

	return info, fullInfoRetrieved, nil
}

// listLeasesFromScheduke sends a request to Scheduke to list all requested and
// in-flight leases for the current user.
func listLeasesFromScheduke(ctx context.Context, flags *authcli.Flags) ([]*schedukepb.TaskWithState, error) {
	user, err := getUserEmail(ctx, flags)
	if err != nil {
		return nil, err
	}

	sc, err := NewLocalSchedukeClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := sc.ReadTaskStates(nil, []string{user}, nil)
	if err != nil {
		return nil, err
	}
	return resp.Tasks, nil
}

// leaseDeviceFromScheduke sends a lease request to Scheduke and waits for the
// request to be fulfilled before returning a device name.
func leaseDeviceFromScheduke(ctx context.Context, flags *authcli.Flags, dims map[string][]string, mins int64) (string, error) {
	user, err := getUserEmail(ctx, flags)
	if err != nil {
		return "", err
	}

	sc, err := NewLocalSchedukeClient(ctx)
	if err != nil {
		return "", err
	}

	t := time.Now()
	req := leaseRequest(dims, mins, user, t)
	scheduleResp, err := sc.ScheduleExecution(req)
	if err != nil {
		return "", err
	}
	leaseID, ok := scheduleResp.GetIds()[schedukeTaskKey]
	if !ok {
		return "", fmt.Errorf("respose %v from Scheduke did not include an ID for the requested lease", scheduleResp)
	}

	leaseIDsList := []int64{leaseID}
	for {
		time.Sleep(pollingInterval)

		resp, err := sc.ReadTaskStates(leaseIDsList, nil, nil)
		if err != nil {
			return "", fmt.Errorf("error polling Scheduke for lease status: %w", err)
		}
		if numTasks := len(resp.GetTasks()); numTasks != 1 {
			return "", fmt.Errorf("response %v from Scheduke returned %d tasks (expected exactly 1)", resp, numTasks)
		}

		taskWithState := resp.GetTasks()[0]
		switch taskWithState.GetState() {
		case schedukepb.TaskState_LAUNCHED:
			return taskWithState.GetDeviceName(), nil
		case schedukepb.TaskState_CANCELED:
			return "", fmt.Errorf("lease %d was unexpectedly cancelled", leaseID)
		case schedukepb.TaskState_EXPIRED:
			return "", fmt.Errorf("lease %d expired without being fulfilled", leaseID)
		case schedukepb.TaskState_COMPLETED:
			return "", fmt.Errorf("lease already launched and completed; consider requesting a longer lease")
		}
	}
}

// leaseRequest constructs a keyed TaskRequestEvent to request a lease from
// Scheduke with the given dimensions and lease length in minutes, for the given
// user, at the given time.
func leaseRequest(dims map[string][]string, mins int64, user string, t time.Time) *schedukepb.KeyedTaskRequestEvents {
	schedukeDims, pool, deviceName := schedukeDimsPoolAndDeviceNameForLease(dims)
	return &schedukepb.KeyedTaskRequestEvents{
		Events: map[int64]*schedukepb.TaskRequestEvent{
			schedukeTaskKey: {
				EventTime:                t.UnixMicro(),
				Deadline:                 t.Add(leaseSchedulingWindow).UnixMicro(),
				Periodic:                 false,
				Priority:                 leasePriority,
				RequestedDimensions:      schedukeDims,
				RealExecutionMinutes:     mins,
				MaxExecutionMinutes:      mins,
				ScheduleBuildRequestJson: "",
				QsAccount:                leasesSchedulingAccount,
				Pool:                     pool,
				Bbid:                     0,
				Asap:                     false,
				TaskStateId:              0,
				DeviceName:               deviceName,
				User:                     user,
			},
		},
	}
}

// schedukeDimsPoolAndDeviceNameForLease converts a simple map[string][]string
// of Swarming dimensions to Scheduke dimensions, sets the default pool if none
// was found, and returns the Scheduke dimensions, pool, and (optional)
// requested device name.
func schedukeDimsPoolAndDeviceNameForLease(dims map[string][]string) (schedukeDims *schedukepb.SwarmingDimensions, pool string, deviceName string) {
	schedukeDimsMap := map[string]*schedukepb.DimValues{}
	for key, vals := range dims {
		if key == poolDimensionKey && len(vals) > 0 {
			pool = vals[0]
		} else if key == deviceNameDimensionKey && len(vals) > 0 {
			deviceName = vals[0]
		}

		schedukeDimsMap[key] = &schedukepb.DimValues{Values: vals}
	}

	if pool == "" {
		pool = defaultPool
		schedukeDimsMap[poolDimensionKey] = &schedukepb.DimValues{Values: []string{pool}}
	}
	schedukeDims = &schedukepb.SwarmingDimensions{DimsMap: schedukeDimsMap}
	return
}

// DeviceInfo contains details about the physical lab setup and machine of a
// particular Swarming device.
type DeviceInfo struct {
	Name     string
	LabSetup *ufspb.MachineLSE
	Machine  *ufspb.Machine
}

// LeaseInfo contains details about a particular lease of a Swarming device.
type LeaseInfo struct {
	Device *DeviceInfo
	Build  *buildbucketpb.Build
}

// getDeviceInfo calls UFS to add information about the given device in-place.
func addDeviceInfo(ctx context.Context, di *DeviceInfo, uc ufsapi.FleetClient) error {
	ctx = ufsCTX(ctx)
	var err error
	di.LabSetup, err = uc.GetMachineLSE(ctx, &ufsapi.GetMachineLSERequest{
		Name: ufsutil.AddPrefix(ufsutil.MachineLSECollection, di.Name),
	})
	if err != nil {
		return err
	}
	// Only attempt to retrieve information about the device's machine if its
	// lab setup contains a machine name.
	machineNames := di.LabSetup.GetMachines()
	if len(machineNames) == 0 || machineNames[0] == "" {
		return nil
	}
	di.Machine, err = uc.GetMachine(ctx, &ufsapi.GetMachineRequest{
		Name: ufsutil.AddPrefix(ufsutil.MachineCollection, machineNames[0]),
	})
	if err != nil {
		return err
	}
	return nil
}

// ufsCTX adds an "os" namespace to the given context, which
// is required for API calls to UFS.
func ufsCTX(ctx context.Context) context.Context {
	osMetadata := metadata.Pairs(ufsutil.Namespace, ufsutil.OSNamespace)
	return metadata.NewOutgoingContext(ctx, osMetadata)
}

// getUserEmail parses the given auth flags and returns the email of the
// authenticated crosfleet user.
func getUserEmail(ctx context.Context, flags *authcli.Flags) (string, error) {
	opts, err := flags.Options()
	if err != nil {
		return "", nil
	}
	authenticator := auth.NewAuthenticator(ctx, auth.SilentLogin, opts)
	tempToken, err := authenticator.GetAccessToken(time.Minute)
	if err != nil {
		return "", err
	}
	authInfo, err := googleoauth.GetTokenInfo(ctx, googleoauth.TokenInfoParams{
		AccessToken: tempToken.AccessToken,
	})
	if err != nil {
		return "", err
	}
	if authInfo.Email == "" {
		return "", fmt.Errorf("no email found for the current user")
	}
	return authInfo.Email, nil
}
