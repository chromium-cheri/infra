// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dutstate provides representation of states of DUT in Swarming
// and reading and updating a state in UFS service.
package dutstate

import (
	"context"
	"log"
	"strings"

	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufsProto "infra/unifiedfleet/api/v1/proto"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

const defaultState = HostNeedsRepair

// Info represent information of the state and last updated time.
type Info struct {
	// State represents the state of the DUT from Swarming.
	State string
	// Time represents time in seconds of the last updated DUT state recorded.
	Time int64
}

// UFSClient represents short set of method of ufsAPI.FleetClient.
type UFSClient interface {
	GetState(ctx context.Context, req *ufsAPI.GetStateRequest, opts ...grpc.CallOption) (*ufsProto.StateRecord, error)
	UpdateState(ctx context.Context, req *ufsAPI.UpdateStateRequest, opts ...grpc.CallOption) (*ufsProto.StateRecord, error)
}

// Read read state from UFS.
//
// If state not exist in the UFS the state will be default and time is 0.
func Read(ctx context.Context, c UFSClient, host string) Info {
	resourceName := makeUFSResourceName(host)

	log.Printf("dutstate: Try to read state for %s", host)
	res, err := c.GetState(ctx, &ufsAPI.GetStateRequest{
		ResourceName: resourceName,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			log.Printf("dutstate: State not initialized for %s;\n %s", host, err)
		} else {
			log.Printf("dutstate: Fail to read state for %s;\n %s", host, err)
		}
		// For deafult state time will not set and equal 0.
		return Info{
			State: string(defaultState),
		}
	}
	return Info{
		State: convertFromUFSState(res.GetState()),
		Time:  res.GetUpdateTime().Seconds,
	}
}

// Update push new DUT state to UFS.
func Update(ctx context.Context, c UFSClient, host, state string) error {
	ufsState := convertToUFSState(state)
	resourceName := makeUFSResourceName(host)

	log.Printf("dutstate: Try to update state %s: %q (%q)", host, state, ufsState)
	_, err := c.UpdateState(ctx, &ufsAPI.UpdateStateRequest{
		State: &ufsProto.StateRecord{
			ResourceName: resourceName,
			State:        ufsState,
		},
	})
	if err != nil {
		return errors.Annotate(err, "failed to update state for %s in UFS", host).Err()
	}
	return nil
}

func convertToUFSState(state string) ufsProto.State {
	hostState := HostState(strings.ToLower(state))
	if s, ok := stateToUFS[hostState]; ok {
		return s
	}
	return ufsProto.State_STATE_UNSPECIFIED
}

func convertFromUFSState(state ufsProto.State) string {
	if s, ok := stateFromUFS[state]; ok {
		return string(s)
	}
	return string(defaultState)
}

func makeUFSResourceName(host string) string {
	return "hosts/" + host
}

// HostState is an enum for host state.
type HostState string

// Valid values for HostState.
const (
	HostReady        HostState = "ready"
	HostNeedsRepair  HostState = "needs_repair"
	HostNeedsReset   HostState = "needs_reset"
	HostRepairFailed HostState = "repair_failed"
	// TODO(xixuan): https://bugs.chromium.org/p/chromium/issues/detail?id=1025040#c19
	// This needs_deploy state may be lost and get changed to needs_repair when the
	// local state file of each bot on drone gets wiped, which usually happens when bots
	// get restarted. Drone container image upgrade, drone server memory overflow, or
	// drone server restart can cause the swarming bots to restart.
	HostNeedsDeploy HostState = "needs_deploy"
	// Device reserved for analysis or hold by lab
	HostReserved HostState = "reserved"
	// Device under manual repair interaction by lab
	HostManualRepair HostState = "manual_repair"
	// Device required manual attention to be fixed
	HostNeedsManualRepair HostState = "needs_manual_repair"
	// Device is not fixable due issues with hardware and has to be replaced
	HostNeedsReplacement HostState = "needs_replacement"
)

var stateToUFS = map[HostState]ufsProto.State{
	HostReady:             ufsProto.State_STATE_SERVING,
	HostNeedsReset:        ufsProto.State_STATE_NEEDS_RESET,
	HostNeedsRepair:       ufsProto.State_STATE_NEEDS_REPAIR,
	HostRepairFailed:      ufsProto.State_STATE_REPAIR_FAILED,
	HostNeedsDeploy:       ufsProto.State_STATE_DEPLOYED_PRE_SERVING,
	HostReserved:          ufsProto.State_STATE_RESERVED,
	HostManualRepair:      ufsProto.State_STATE_DEPLOYED_TESTING,
	HostNeedsManualRepair: ufsProto.State_STATE_DISABLED,
	HostNeedsReplacement:  ufsProto.State_STATE_DECOMMISSIONED,
}

var stateFromUFS = map[ufsProto.State]HostState{
	ufsProto.State_STATE_SERVING:              HostReady,
	ufsProto.State_STATE_NEEDS_RESET:          HostNeedsReset,
	ufsProto.State_STATE_NEEDS_REPAIR:         HostNeedsRepair,
	ufsProto.State_STATE_REPAIR_FAILED:        HostRepairFailed,
	ufsProto.State_STATE_DEPLOYED_PRE_SERVING: HostNeedsDeploy,
	ufsProto.State_STATE_RESERVED:             HostReserved,
	ufsProto.State_STATE_DEPLOYED_TESTING:     HostManualRepair,
	ufsProto.State_STATE_DISABLED:             HostNeedsManualRepair,
	ufsProto.State_STATE_DECOMMISSIONED:       HostNeedsReplacement,
}
