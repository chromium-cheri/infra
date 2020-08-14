// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dutstate implements reading and updating a DUT state stored on UFS service.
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

const defaultState = "needs_repair"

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
			State: defaultState,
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
	state = strings.ToLower(state)
	if s, ok := stateToUFS[state]; ok {
		return s
	}
	return ufsProto.State_STATE_UNSPECIFIED
}

func convertFromUFSState(state ufsProto.State) string {
	if s, ok := stateFromUFS[state]; ok {
		return s
	}
	return defaultState
}

func makeUFSResourceName(host string) string {
	return "hosts/" + host
}

var stateToUFS = map[string]ufsProto.State{
	"ready":               ufsProto.State_STATE_SERVING,
	"needs_reset":         ufsProto.State_STATE_NEEDS_RESET,
	"needs_repair":        ufsProto.State_STATE_NEEDS_REPAIR,
	"repair_failed":       ufsProto.State_STATE_REPAIR_FAILED,
	"needs_deploy":        ufsProto.State_STATE_DEPLOYED_PRE_SERVING,
	"needs_manual_repair": ufsProto.State_STATE_DISABLED,
	"manual_repair":       ufsProto.State_STATE_DEPLOYED_TESTING,
	"needs_replacement":   ufsProto.State_STATE_DECOMMISSIONED,
	"reserved":            ufsProto.State_STATE_RESERVED,
}

var stateFromUFS = map[ufsProto.State]string{
	ufsProto.State_STATE_SERVING:              "ready",
	ufsProto.State_STATE_NEEDS_RESET:          "needs_reset",
	ufsProto.State_STATE_NEEDS_REPAIR:         "needs_repair",
	ufsProto.State_STATE_REPAIR_FAILED:        "repair_failed",
	ufsProto.State_STATE_DEPLOYED_PRE_SERVING: "needs_deploy",
	ufsProto.State_STATE_DISABLED:             "needs_manual_repair",
	ufsProto.State_STATE_DEPLOYED_TESTING:     "manual_repair",
	ufsProto.State_STATE_DECOMMISSIONED:       "needs_replacement",
	ufsProto.State_STATE_RESERVED:             "reserved",
}
