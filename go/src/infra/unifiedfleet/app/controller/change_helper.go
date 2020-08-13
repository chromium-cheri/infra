// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	ufspb "infra/unifiedfleet/api/v1/proto"
)

// LogDeleteRackChanges logs the changes for deleting rack
func (hc *HistoryClient) LogDeleteRackChanges(rackID string, switchIDs, kvmIDs, rpmIDs []string) {
	hc.LogRackChanges(&ufspb.Rack{Name: rackID}, nil)
	for _, m := range switchIDs {
		hc.LogSwitchChanges(&ufspb.Switch{Name: m}, nil)
	}
	for _, m := range kvmIDs {
		hc.LogKVMChanges(&ufspb.KVM{Name: m}, nil)
	}
	for _, m := range rpmIDs {
		hc.LogRPMChanges(&ufspb.RPM{Name: m}, nil)
	}
}

// LogAddRackChanges logs the changes for adding rack
func (hc *HistoryClient) LogAddRackChanges(rack *ufspb.Rack, switches []*ufspb.Switch, kvms []*ufspb.KVM, rpms []*ufspb.RPM) {
	hc.LogRackChanges(nil, rack)
	for _, m := range switches {
		hc.LogSwitchChanges(nil, m)
	}
	for _, m := range kvms {
		hc.LogKVMChanges(nil, m)
	}
	for _, m := range rpms {
		hc.LogRPMChanges(nil, m)
	}
}

// LogDeleteMachineChanges logs the changes for deleting machine
func (hc *HistoryClient) LogDeleteMachineChanges(machineID string, nicIDs []string, dracID string) {
	hc.LogMachineChanges(&ufspb.Machine{Name: machineID}, nil)
	for _, m := range nicIDs {
		hc.LogNicChanges(&ufspb.Nic{Name: m}, nil)
	}
	if dracID != "" {
		hc.LogDracChanges(&ufspb.Drac{Name: dracID}, nil)
	}
}

// LogAddMachineChanges logs the changes for adding machine
func (hc *HistoryClient) LogAddMachineChanges(machine *ufspb.Machine, nics []*ufspb.Nic, drac *ufspb.Drac) {
	hc.LogMachineChanges(nil, machine)
	for _, m := range nics {
		hc.LogNicChanges(nil, m)
	}
	hc.LogDracChanges(nil, drac)
}
