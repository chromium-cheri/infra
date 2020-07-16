// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	"go.chromium.org/luci/common/logging"
	crimson "go.chromium.org/luci/machine-db/api/crimson/v1"

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/datastore"
	"infra/unifiedfleet/app/model/state"
	"infra/unifiedfleet/app/util"
)

// ImportStates imports states of UFS resources.
func ImportStates(ctx context.Context, machines []*crimson.Machine, racks []*crimson.Rack, hosts []*crimson.PhysicalHost, vms []*crimson.VM, vlans []*crimson.VLAN, kvms []*crimson.KVM, switches []*crimson.Switch, pageSize int) (*datastore.OpResults, error) {
	var allRes datastore.OpResults
	states := make([]*ufspb.StateRecord, 0)
	statesMap := make(map[string]bool, 0)
	logging.Debugf(ctx, "collecting states of machines")
	for _, m := range machines {
		resourceName := util.AddPrefix(util.MachineCollection, m.GetName())
		states = append(states, &ufspb.StateRecord{
			ResourceName: resourceName,
			State:        util.ToState(m.GetState()),
			User:         util.DefaultImporter,
		})
		statesMap[resourceName] = true
	}
	logging.Debugf(ctx, "collecting states of racks")
	for _, m := range racks {
		resourceName := util.AddPrefix(util.RackCollection, m.GetName())
		states = append(states, &ufspb.StateRecord{
			ResourceName: resourceName,
			State:        util.ToState(m.GetState()),
			User:         util.DefaultImporter,
		})
		statesMap[resourceName] = true
	}
	logging.Debugf(ctx, "collecting states of hosts")
	for _, m := range hosts {
		resourceName := util.AddPrefix(util.MachineLSECollection, m.GetName())
		states = append(states, &ufspb.StateRecord{
			ResourceName: resourceName,
			State:        util.ToState(m.GetState()),
			User:         util.DefaultImporter,
		})
		statesMap[resourceName] = true
	}
	logging.Debugf(ctx, "collecting states of vms")
	for _, vm := range vms {
		resourceName := util.AddPrefix(util.VMCollection, vm.GetName())
		states = append(states, &ufspb.StateRecord{
			ResourceName: resourceName,
			State:        util.ToState(vm.GetState()),
			User:         util.DefaultImporter,
		})
		statesMap[resourceName] = true
	}
	logging.Debugf(ctx, "collecting states of vlans")
	for _, vlan := range vlans {
		resourceName := util.GetBrowserLabName(util.Int64ToStr(vlan.GetId()))
		states = append(states, &ufspb.StateRecord{
			ResourceName: resourceName,
			State:        util.ToState(vlan.GetState()),
			User:         util.DefaultImporter,
		})
		statesMap[resourceName] = true
	}
	logging.Debugf(ctx, "collecting states of kvms")
	for _, kvm := range kvms {
		resourceName := util.AddPrefix(util.KVMCollection, kvm.GetName())
		states = append(states, &ufspb.StateRecord{
			ResourceName: resourceName,
			State:        util.ToState(kvm.GetState()),
			User:         util.DefaultImporter,
		})
		statesMap[resourceName] = true
	}
	logging.Debugf(ctx, "collecting states of switches")
	for _, sw := range switches {
		resourceName := util.AddPrefix(util.SwitchCollection, sw.GetName())
		states = append(states, &ufspb.StateRecord{
			ResourceName: resourceName,
			State:        util.ToState(sw.GetState()),
			User:         util.DefaultImporter,
		})
		statesMap[resourceName] = true
	}

	// Clean non-existing resources first
	stateRes, err := state.GetAllStates(ctx)
	if err != nil {
		return nil, err
	}
	var stateToDelete []string
	for _, sr := range stateRes.Passed() {
		s := sr.Data.(*ufspb.StateRecord)
		if _, ok := statesMap[s.GetResourceName()]; !ok {
			stateToDelete = append(stateToDelete, s.GetResourceName())
		}
	}
	logging.Debugf(ctx, "Deleting %d non-existing states", len(stateToDelete))
	for i := 0; ; i += pageSize {
		end := util.Min(i+pageSize, len(stateToDelete))
		res := state.DeleteStates(ctx, stateToDelete[i:end])
		allRes = append(allRes, *res...)
		if i+pageSize >= len(stateToDelete) {
			break
		}
	}

	// Importing existing resources
	logging.Debugf(ctx, "Importing %d states", len(states))
	for i := 0; ; i += pageSize {
		end := util.Min(i+pageSize, len(states))
		res, err := state.ImportStateRecords(ctx, states[i:end])
		allRes = append(allRes, *res...)
		if err != nil {
			return &allRes, err
		}
		if i+pageSize >= len(states) {
			break
		}
	}
	return &allRes, nil
}

// UpdateState updates state record for a resource.
func UpdateState(ctx context.Context, stateRecord *ufspb.StateRecord) (*ufspb.StateRecord, error) {
	return state.UpdateStateRecord(ctx, stateRecord)
}

// GetState returns state record for a resource.
func GetState(ctx context.Context, resourceName string) (*ufspb.StateRecord, error) {
	return state.GetStateRecord(ctx, resourceName)
}
