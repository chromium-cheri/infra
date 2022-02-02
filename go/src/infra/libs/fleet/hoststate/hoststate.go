// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package hoststate provides representation of states of a host in Swarming
// from UFS
package hoststate

import (
	ufsProto "infra/unifiedfleet/api/v1/models"
)

// State is an enum for host state.
type State string

// All host states.
const (
	// Device ready to run tests.
	Ready State = "ready"
	// Provisioning failed on the device and required verified and repair.
	NeedsRepair State = "needs_repair"
	// Device did not recovered after running repair task on it.
	RepairFailed State = "repair_failed"
	// Device state when state is not present or cannot be read from UFS.
	Unknown State = "unknown"
)

var stateToUFS = map[State]ufsProto.State{
	Ready:        ufsProto.State_STATE_SERVING,
	NeedsRepair:  ufsProto.State_STATE_NEEDS_REPAIR,
	RepairFailed: ufsProto.State_STATE_REPAIR_FAILED,
}

var stateFromUFS = map[ufsProto.State]State{
	ufsProto.State_STATE_SERVING:       Ready,
	ufsProto.State_STATE_NEEDS_REPAIR:  NeedsRepair,
	ufsProto.State_STATE_REPAIR_FAILED: RepairFailed,
}

// ConvertToUFSState converts local state to the UFS representation.
func ConvertToUFSState(state State) ufsProto.State {
	if ufsState, ok := stateToUFS[state]; ok {
		return ufsState
	}
	return ufsProto.State_STATE_UNSPECIFIED
}

// ConvertFromUFSState converts UFS state to local representation.
func ConvertFromUFSState(state ufsProto.State) State {
	if s, ok := stateFromUFS[state]; ok {
		return s
	}
	return Unknown
}

// String provides string representation of the host state.
func (s State) String() string {
	return string(s)
}
